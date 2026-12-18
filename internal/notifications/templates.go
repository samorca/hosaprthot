package notifications

import (
	"bytes"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"

	"github.com/samorca/gcirh/internal/platform/identifiers"
)

// -------------------------------------------------------------------------
// Renderer
// -------------------------------------------------------------------------

// TemplateRenderer renders a persisted notification Template into stable
// notification content.
//
// Rendering does not perform delivery and does not persist anything.
type TemplateRenderer interface {
	Render(
		template Template,
		data TemplateData,
	) (*TemplateRenderResult, error)
}

// GoTemplateRenderer renders templates using Go's standard template engines.
//
// Subject and plain-text bodies use text/template.
//
// HTML bodies use html/template so inserted values are escaped according to
// their HTML context.
type GoTemplateRenderer struct{}

// NewGoTemplateRenderer creates the default notification template renderer.
func NewGoTemplateRenderer() *GoTemplateRenderer {
	return &GoTemplateRenderer{}
}

var _ TemplateRenderer = (*GoTemplateRenderer)(nil)

// -------------------------------------------------------------------------
// Render
// -------------------------------------------------------------------------

func (r *GoTemplateRenderer) Render(
	source Template,
	data TemplateData,
) (*TemplateRenderResult, error) {
	if source.IsDeleted() {
		return nil, ErrTemplateDeleted(
			source.ID,
		)
	}

	if !source.Active {
		return nil, ErrTemplateInactive(
			source.ID,
		)
	}

	if err := ValidateTemplate(source); err != nil {
		return nil, err
	}

	if err := validateTemplateData(
		data,
	); err != nil {
		return nil, err
	}

	safeData := cloneTemplateData(
		data,
	)

	var subject *string

	if source.SubjectTemplate != nil {
		rendered, err := renderTextTemplate(
			source.ID,
			"subject_template",
			*source.SubjectTemplate,
			safeData,
		)
		if err != nil {
			return nil, err
		}

		rendered = strings.TrimSpace(
			rendered,
		)

		if rendered != "" {
			subject = &rendered
		}
	}

	textBody, err := renderTextTemplate(
		source.ID,
		"text_template",
		source.TextTemplate,
		safeData,
	)
	if err != nil {
		return nil, err
	}

	var htmlBody *string

	if source.HTMLTemplate != nil {
		rendered, err :=
			renderHTMLTemplate(
				source.ID,
				"html_template",
				*source.HTMLTemplate,
				safeData,
			)
		if err != nil {
			return nil, err
		}

		rendered =
			strings.TrimSpace(rendered)

		if rendered != "" {
			htmlBody = &rendered
		}
	}

	message := NormalizeRenderedMessage(
		RenderedMessage{
			Subject: subject,

			TextBody: textBody,

			HTMLBody: htmlBody,
		},
	)

	if err := ValidateRenderedMessage(
		source.Channel,
		message,
	); err != nil {
		return nil, err
	}

	return &TemplateRenderResult{
		Message: message,
	}, nil
}

// -------------------------------------------------------------------------
// Text Rendering
// -------------------------------------------------------------------------

func renderTextTemplate(
	templateID interface {
		String() string
	},
	field string,
	source string,
	data TemplateData,
) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", ErrTemplateParse(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			errors.New(
				"template source is empty",
			),
		)
	}

	name := templateID.String() +
		":" +
		field

	parsed, err :=
		texttemplate.New(name).
			Option("missingkey=error").
			Parse(source)
	if err != nil {
		return "", ErrTemplateParse(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			err,
		)
	}

	var buffer bytes.Buffer

	if err := parsed.Execute(
		&buffer,
		data,
	); err != nil {
		return "", ErrTemplateRender(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			err,
		)
	}

	return buffer.String(), nil
}

// -------------------------------------------------------------------------
// HTML Rendering
// -------------------------------------------------------------------------

func renderHTMLTemplate(
	templateID interface {
		String() string
	},
	field string,
	source string,
	data TemplateData,
) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", ErrTemplateParse(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			errors.New(
				"template source is empty",
			),
		)
	}

	name := templateID.String() +
		":" +
		field

	parsed, err :=
		htmltemplate.New(name).
			Option("missingkey=error").
			Parse(source)
	if err != nil {
		return "", ErrTemplateParse(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			err,
		)
	}

	var buffer bytes.Buffer

	if err := parsed.Execute(
		&buffer,
		data,
	); err != nil {
		return "", ErrTemplateRender(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			err,
		)
	}

	return buffer.String(), nil
}

// -------------------------------------------------------------------------
// Template Compilation Validation
// -------------------------------------------------------------------------

// ValidateTemplateSyntax verifies that all configured template sources compile.
//
// This should be called when templates are created or updated so syntax errors
// are rejected before a notification is queued.
func ValidateTemplateSyntax(
	source Template,
) error {
	if err := ValidateTemplate(source); err != nil {
		return err
	}

	if source.SubjectTemplate != nil {
		if err := validateTextTemplateSyntax(
			source.ID,
			"subject_template",
			*source.SubjectTemplate,
		); err != nil {
			return err
		}
	}

	if err := validateTextTemplateSyntax(
		source.ID,
		"text_template",
		source.TextTemplate,
	); err != nil {
		return err
	}

	if source.HTMLTemplate != nil {
		if err := validateHTMLTemplateSyntax(
			source.ID,
			"html_template",
			*source.HTMLTemplate,
		); err != nil {
			return err
		}
	}

	return nil
}

func validateTextTemplateSyntax(
	templateID interface {
		String() string
	},
	field string,
	source string,
) error {
	name := templateID.String() +
		":" +
		field

	_, err :=
		texttemplate.New(name).
			Option("missingkey=error").
			Parse(source)
	if err != nil {
		return ErrTemplateParse(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			err,
		)
	}

	return nil
}

func validateHTMLTemplateSyntax(
	templateID interface {
		String() string
	},
	field string,
	source string,
) error {
	name := templateID.String() +
		":" +
		field

	_, err :=
		htmltemplate.New(name).
			Option("missingkey=error").
			Parse(source)
	if err != nil {
		return ErrTemplateParse(
			parseTemplateIdentifier(
				templateID,
			),
			field,
			err,
		)
	}

	return nil
}

// -------------------------------------------------------------------------
// Template Data Helpers
// -------------------------------------------------------------------------

// MergeTemplateData combines several template-data objects.
//
// Later objects replace earlier values with the same top-level key.
//
// The returned map is always independent from the input maps.
func MergeTemplateData(
	values ...TemplateData,
) TemplateData {
	result := make(TemplateData)

	for _, value := range values {
		for key, item := range value {
			result[key] = item
		}
	}

	return TemplateData(
		cloneTemplateData(
			result,
		),
	)
}

// TemplateDataFromMap creates an independent TemplateData object.
func TemplateDataFromMap(
	value map[string]any,
) TemplateData {
	if value == nil {
		return TemplateData{}
	}

	return TemplateData(
		cloneTemplateData(value),
	)
}

// -------------------------------------------------------------------------
// Internal Identifier Adapter
// -------------------------------------------------------------------------
//
// Error constructors use identifiers.ID while rendering helpers only require
// a String method. This small adapter keeps the rendering helpers focused on
// rendering while preserving the domain error type.

func parseTemplateIdentifier(
	value interface {
		String() string
	},
) identifiers.ID {
	return identifiers.ID(
		value.String(),
	)
}

// -------------------------------------------------------------------------
// Compile-Time Error Adapter
// -------------------------------------------------------------------------

// The following wrappers keep template rendering errors associated with the
// actual domain template identifier.
func templateParseError(
	templateID fmt.Stringer,
	field string,
	err error,
) error {
	return ErrTemplateParse(
		parseTemplateIdentifier(
			templateID,
		),
		field,
		err,
	)
}
