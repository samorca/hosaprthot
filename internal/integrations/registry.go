package integrations

import (
	"context"
	"fmt"
	"strings"

	"github.com/samorca/gcirh/internal/notifications"
	"github.com/samorca/gcirh/internal/payments"
)

type PaymentProviderRegistry struct {
	providers map[string]payments.Provider
}

func NewPaymentProviderRegistry(
	providers ...payments.Provider,
) (*PaymentProviderRegistry, error) {
	registry := &PaymentProviderRegistry{
		providers: make(map[string]payments.Provider, len(providers)),
	}
	for _, provider := range providers {
		if provider == nil {
			return nil, fmt.Errorf("payment provider must not be nil")
		}
		name := strings.ToUpper(strings.TrimSpace(provider.Name()))
		if name == "" {
			return nil, fmt.Errorf("payment provider name must not be empty")
		}
		if _, exists := registry.providers[name]; exists {
			return nil, fmt.Errorf("payment provider %q is registered more than once", name)
		}
		registry.providers[name] = provider
	}
	return registry, nil
}

func (r *PaymentProviderRegistry) Get(name string) (payments.Provider, error) {
	if r == nil {
		return nil, fmt.Errorf("payment provider registry is not initialized")
	}
	provider, ok := r.providers[strings.ToUpper(strings.TrimSpace(name))]
	if !ok {
		return nil, fmt.Errorf("payment provider %q is not configured", name)
	}
	return provider, nil
}

type WebhookVerifierRegistry struct {
	verifiers map[string]payments.WebhookVerifier
}

func NewWebhookVerifierRegistry(
	verifiers ...payments.WebhookVerifier,
) (*WebhookVerifierRegistry, error) {
	registry := &WebhookVerifierRegistry{
		verifiers: make(map[string]payments.WebhookVerifier, len(verifiers)),
	}
	for _, verifier := range verifiers {
		if verifier == nil {
			return nil, fmt.Errorf("payment webhook verifier must not be nil")
		}
		name := strings.ToUpper(strings.TrimSpace(verifier.ProviderName()))
		if name == "" {
			return nil, fmt.Errorf("payment webhook provider name must not be empty")
		}
		if _, exists := registry.verifiers[name]; exists {
			return nil, fmt.Errorf("payment webhook verifier %q is registered more than once", name)
		}
		registry.verifiers[name] = verifier
	}
	return registry, nil
}

func (r *WebhookVerifierRegistry) GetWebhookVerifier(
	name string,
) (payments.WebhookVerifier, error) {
	if r == nil {
		return nil, fmt.Errorf("payment webhook verifier registry is not initialized")
	}
	verifier, ok := r.verifiers[strings.ToUpper(strings.TrimSpace(name))]
	if !ok {
		return nil, fmt.Errorf("payment webhook verifier %q is not configured", name)
	}
	return verifier, nil
}

type EmailSenderResolver struct {
	sender notifications.EmailSender
}

func NewEmailSenderResolver(sender notifications.EmailSender) (*EmailSenderResolver, error) {
	if sender == nil {
		return nil, fmt.Errorf("email sender must not be nil")
	}
	if strings.TrimSpace(sender.Name()) == "" {
		return nil, fmt.Errorf("email sender name must not be empty")
	}
	return &EmailSenderResolver{sender: sender}, nil
}

func (r *EmailSenderResolver) ResolveEmailSender(
	_ context.Context,
	_ notifications.Notification,
) (notifications.EmailSender, error) {
	if r == nil || r.sender == nil {
		return nil, fmt.Errorf("email sender resolver is not initialized")
	}
	return r.sender, nil
}
