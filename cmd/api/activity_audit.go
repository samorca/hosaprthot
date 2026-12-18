package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/auth"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/logging"
)

const capturedActivityResponseBytes = 64 * 1024

func activityAuditedAuthentication(
	authentication httpserver.Middleware,
	auditService *audit.Service,
	logger *slog.Logger,
) httpserver.Middleware {
	return func(next http.Handler) http.Handler {
		return authentication(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, scope := audit.WithActivityScope(r.Context())
			captured := &activityResponseWriter{
				ResponseWriter: w,
				captureBody:    isMutationMethod(r.Method),
			}
			recordActivity := func(panicStatus int) {
				if scope.Recorded() || auditService == nil {
					return
				}
				principal, ok := auth.PrincipalFromRequest(r)
				if !ok {
					return
				}
				action, resourceType, resourceID, propertyID := activityResource(r)
				status := captured.status
				if panicStatus != 0 {
					status = panicStatus
				} else if captured.writeFailed {
					status = http.StatusInternalServerError
				} else if status == 0 {
					status = http.StatusOK
				}
				actorID := principal.UserID.String()
				actor := audit.Actor{
					Type: audit.ActorTypeUser,
					ID:   &actorID,
				}
				if label := strings.TrimSpace(principal.DisplayName); label != "" {
					actor.Label = &label
				}
				metadata := audit.Data{
					"method":        r.Method,
					"route_pattern": r.Pattern,
					"status_code":   status,
				}
				if organizationID := strings.TrimSpace(r.PathValue("organizationID")); organizationID != "" {
					metadata["organization_id"] = organizationID
				}
				input := audit.RecordInput{
					PropertyID: propertyID,
					Actor:      actor,
					Action:     action,
					Resource:   audit.Resource{Type: resourceType, ID: resourceID},
					Outcome:    activityOutcome(status),
					Source:     activityStringPointer("api"),
					UserAgent:  activityStringPointer(r.UserAgent()),
					RequestID:  activityStringPointer(httpserver.RequestIDFromRequest(r)),
					Metadata:   metadata,
				}
				if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
					input.IPAddress = &host
				} else if net.ParseIP(r.RemoteAddr) != nil {
					input.IPAddress = activityStringPointer(r.RemoteAddr)
				}
				if status >= http.StatusBadRequest {
					message := "Authenticated API request failed"
					if status == http.StatusUnauthorized || status == http.StatusForbidden {
						message = "Authenticated API request was denied"
					}
					input.Message = &message
				}
				if id := capturedResponseID(captured); id != "" {
					resourceID = &id
					input.Resource.ID = resourceID
					input.Resource.Type = createdResourceType(r.Pattern, resourceType)
				}
				if _, err := auditService.Record(r.Context(), input); err != nil {
					logger.ErrorContext(
						r.Context(),
						"failed to record authenticated API activity",
						slog.String("action", action),
						logging.Error(err),
					)
				}
			}
			defer func() {
				if recovered := recover(); recovered != nil {
					recordActivity(http.StatusInternalServerError)
					panic(recovered)
				}
				recordActivity(0)
			}()
			next.ServeHTTP(captured, r.WithContext(ctx))
		}))
	}
}

func activityResource(
	r *http.Request,
) (string, string, *string, *identifiers.ID) {
	pattern := strings.TrimSpace(r.Pattern)
	parts := strings.Fields(pattern)
	if len(parts) == 2 {
		pattern = parts[1]
	}
	segments := strings.Split(strings.Trim(pattern, "/"), "/")
	resourceType := "api_request"
	for index := len(segments) - 1; index >= 0; index-- {
		segment := segments[index]
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			name := strings.TrimSuffix(strings.TrimPrefix(segment, "{"), "}")
			value := strings.TrimSpace(r.PathValue(name))
			if value == "" {
				continue
			}
			resourceType = nearestStaticSegment(segments, index)
			propertyID := propertyIDFromRoute(r, segments, index, name, value)
			return activityAction(r.Method, segments), resourceType, &value, propertyID
		}
	}
	if len(segments) > 0 {
		resourceType = segments[len(segments)-1]
	}
	propertyID := propertyIDFromRoute(r, segments, -1, "", "")
	return activityAction(r.Method, segments), resourceType, nil, propertyID
}

func nearestStaticSegment(segments []string, index int) string {
	for i := index - 1; i >= 0; i-- {
		if segment := strings.TrimSpace(segments[i]); segment != "" &&
			!strings.HasPrefix(segment, "{") {
			return segment
		}
	}
	return "api_request"
}

func propertyIDFromRoute(
	r *http.Request,
	segments []string,
	resourceIndex int,
	resourceName string,
	resourceValue string,
) *identifiers.ID {
	value := strings.TrimSpace(r.PathValue("propertyID"))
	if value == "" {
		for i, segment := range segments {
			if segment != "properties" || i+1 >= len(segments) {
				continue
			}
			next := segments[i+1]
			if strings.HasPrefix(next, "{") && strings.HasSuffix(next, "}") {
				name := strings.TrimSuffix(strings.TrimPrefix(next, "{"), "}")
				value = strings.TrimSpace(r.PathValue(name))
				break
			}
		}
	}
	if value == "" && resourceName == "id" && resourceTypeForID(segments, resourceIndex) == "properties" {
		value = resourceValue
	}
	if value == "" {
		return nil
	}
	id, err := identifiers.Parse(value)
	if err != nil {
		return nil
	}
	return &id
}

func resourceTypeForID(segments []string, index int) string {
	return nearestStaticSegment(segments, index)
}

func activityAction(method string, segments []string) string {
	parts := make([]string, 0, len(segments)+2)
	parts = append(parts, "staff_activity", strings.ToLower(method))
	for _, segment := range segments {
		segment = strings.Trim(segment, "{}")
		segment = strings.ToLower(segment)
		if segment == "api" || segment == "v1" || segment == "" {
			continue
		}
		parts = append(parts, segment)
	}
	action := strings.Join(parts, ".")
	if len(action) > 128 {
		action = action[:128]
	}
	return action
}

func activityOutcome(status int) audit.Outcome {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return audit.OutcomeDenied
	case status >= http.StatusBadRequest:
		return audit.OutcomeFailed
	default:
		return audit.OutcomeSucceeded
	}
}

func isMutationMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	default:
		return false
	}
}

func createdResourceType(pattern, fallback string) string {
	parts := strings.Fields(strings.TrimSpace(pattern))
	if len(parts) == 2 {
		pattern = parts[1]
	}
	segments := strings.Split(strings.Trim(pattern, "/"), "/")
	for i := len(segments) - 1; i >= 0; i-- {
		segment := strings.ToLower(strings.Trim(segments[i], "{}"))
		if segment == "" || segment == "api" || segment == "v1" ||
			segment == "create" || segment == "update" || segment == "delete" ||
			segment == "activate" || segment == "deactivate" || segment == "confirm" {
			continue
		}
		return segment
	}
	return fallback
}

func capturedResponseID(writer *activityResponseWriter) string {
	if writer == nil || writer.status < 200 || writer.status >= 300 ||
		!strings.Contains(strings.ToLower(writer.Header().Get("Content-Type")), "application/json") {
		return ""
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(writer.body.Bytes(), &result); err != nil {
		return ""
	}
	var value string
	id := result["id"]
	if len(id) == 0 {
		var data map[string]json.RawMessage
		if err := json.Unmarshal(result["data"], &data); err == nil {
			id = data["id"]
		}
	}
	if err := json.Unmarshal(id, &value); err != nil {
		return ""
	}
	if _, err := identifiers.Parse(value); err != nil {
		return ""
	}
	return value
}

type activityResponseWriter struct {
	http.ResponseWriter
	status      int
	body        bytes.Buffer
	captureBody bool
	writeFailed bool
}

func (w *activityResponseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *activityResponseWriter) Write(value []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	if w.captureBody && w.body.Len() < capturedActivityResponseBytes {
		remaining := capturedActivityResponseBytes - w.body.Len()
		capture := value
		if len(capture) > remaining {
			capture = capture[:remaining]
		}
		_, _ = w.body.Write(capture)
	}
	written, err := w.ResponseWriter.Write(value)
	if err != nil {
		w.writeFailed = true
	}
	return written, err
}

func (w *activityResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *activityResponseWriter) Flush() {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func activityStringPointer(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
