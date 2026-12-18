package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/samorca/gcirh/internal/audit"
	"github.com/samorca/gcirh/internal/auth"
	"github.com/samorca/gcirh/internal/availability"
	"github.com/samorca/gcirh/internal/billing"
	"github.com/samorca/gcirh/internal/dining"
	"github.com/samorca/gcirh/internal/guests"
	"github.com/samorca/gcirh/internal/housekeeping"
	"github.com/samorca/gcirh/internal/integrations"
	brevoclient "github.com/samorca/gcirh/internal/integrations/brevo"
	paystackclient "github.com/samorca/gcirh/internal/integrations/paystack"
	"github.com/samorca/gcirh/internal/maintenance"
	"github.com/samorca/gcirh/internal/notifications"
	"github.com/samorca/gcirh/internal/organizations"
	"github.com/samorca/gcirh/internal/payments"
	"github.com/samorca/gcirh/internal/platform/config"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/httpserver"
	"github.com/samorca/gcirh/internal/pricing"
	"github.com/samorca/gcirh/internal/properties"
	"github.com/samorca/gcirh/internal/reporting"
	"github.com/samorca/gcirh/internal/reservations"
	"github.com/samorca/gcirh/internal/rooms"
	"github.com/samorca/gcirh/internal/staffprofiles"
	"github.com/samorca/gcirh/internal/stays"
	"github.com/samorca/gcirh/internal/users"
	"github.com/samorca/gcirh/internal/websiteimages"
)

func newRouteRegistrars(
	db database.Querier,
	transactions database.TransactionManager,
	cfg config.Config,
	logger *slog.Logger,
) ([]httpserver.RouteRegistrar, error) {
	registrars := make(
		[]httpserver.RouteRegistrar,
		0,
		16,
	)

	permissionChecker := postgresPermissionChecker{
		db: db,
	}
	auditService, err := audit.NewService(
		audit.ServiceConfig{
			Repository: audit.NewPostgresRepository(),
			Database:   db,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create audit service: %w", err)
	}

	tokenManager, err := auth.NewJWTTokenManager(
		auth.TokenConfig{
			Issuer:            cfg.Auth.Issuer,
			Audience:          cfg.App.Name + "-api",
			AccessTokenSecret: cfg.Auth.AccessTokenSecret,
			AccessTokenTTL:    cfg.Auth.AccessTokenTTL,
			RefreshTokenTTL:   cfg.Auth.RefreshTokenTTL,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create authentication token manager: %w", err)
	}

	userService, err := users.NewService(
		users.ServiceConfig{
			Repository: users.NewPostgresRepository(),
			Database:   db,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create user service: %w", err)
	}

	passwordHasher, err := auth.NewDefaultPasswordHasher()
	if err != nil {
		return nil, fmt.Errorf("create authentication password hasher: %w", err)
	}

	authService, err := auth.NewService(
		auth.ServiceConfig{
			Repository:     auth.NewPostgresRepository(),
			Database:       db,
			Users:          userService,
			PasswordHasher: passwordHasher,
			TokenManager:   tokenManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create authentication service: %w", err)
	}

	authHandler, err := auth.NewHandler(
		auth.HandlerConfig{
			Service: authService,
			Logger:  logger,
			SecureCookies: cfg.App.Environment ==
				config.EnvironmentProduction,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create authentication handler: %w", err)
	}

	authenticate := activityAuditedAuthentication(
		auth.Authentication(authService, logger),
		auditService,
		logger,
	)
	trustedOrigin := auth.RequireTrustedOrigin(
		cfg.CORS.AllowedOrigins,
	)
	globalAccess := func(permission string) []httpserver.Middleware {
		return []httpserver.Middleware{
			trustedOrigin,
			authenticate,
			auth.RequirePermission(
				permissionChecker,
				permission,
				logger,
			),
		}
	}
	propertyScopedAccess := func(permission string) []httpserver.Middleware {
		return []httpserver.Middleware{
			trustedOrigin,
			authenticate,
			auth.RequirePropertyPermission(
				permissionChecker,
				"propertyID",
				permission,
				logger,
			),
		}
	}
	propertyRecordScopedAccess := func(permission string) []httpserver.Middleware {
		return []httpserver.Middleware{
			trustedOrigin,
			authenticate,
			auth.RequirePropertyPermission(
				permissionChecker,
				"id",
				permission,
				logger,
			),
		}
	}
	propertyDirectoryScope := httpserver.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, err := auth.RequirePrincipal(r)
			if err != nil {
				httpserver.WriteError(w, r, err)
				return
			}
			ctx := properties.WithListUserID(r.Context(), principal.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	organizationAccess := func(permission string) []httpserver.Middleware {
		return []httpserver.Middleware{
			trustedOrigin,
			authenticate,
			auth.RequireOrganizationPermission(
				permissionChecker,
				"organizationID",
				permission,
				logger,
			),
		}
	}
	publicAccess := []httpserver.Middleware{
		trustedOrigin,
	}

	authRoutes, err := auth.NewRoutes(
		auth.RoutesConfig{
			Handler:          authHandler,
			PublicMiddleware: publicAccess,
			AuthenticatedMiddleware: []httpserver.Middleware{
				trustedOrigin,
				authenticate,
			},
			AdminMiddleware: globalAccess("session.manage"),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create authentication routes: %w", err)
	}
	registrars = append(registrars, authRoutes)

	propertyService, err := properties.NewService(
		properties.ServiceConfig{
			Repository:   properties.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create property service: %w", err)
	}

	roomService, err := rooms.NewService(
		rooms.ServiceConfig{
			Repository: rooms.NewPostgresRepository(),
			Database:   db,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create room service: %w", err)
	}

	guestService, err := guests.NewService(
		guests.ServiceConfig{
			Repository: guests.NewPostgresRepository(),
			Database:   db,
			Properties: propertyService,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create guest service: %w", err)
	}
	var guestIdentityService *guests.IdentityService
	var identityKeyring *guests.IdentityKeyring
	if len(cfg.GuestIdentity.Keys) > 0 {
		identityKeyring, err = guests.NewIdentityKeyring(
			cfg.GuestIdentity.ActiveKeyID,
			cfg.GuestIdentity.Keys,
		)
		if err != nil {
			return nil, fmt.Errorf("create guest identity encryption keyring: %w", err)
		}
		guestIdentityService, err = guests.NewIdentityService(
			guests.IdentityServiceConfig{
				Repository: guests.NewPostgresIdentityRepository(),
				Guests:     guestService,
				Database:   db,
				Keyring:    identityKeyring,
				Retention:  cfg.GuestIdentity.RetentionPeriod,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("create guest identity service: %w", err)
		}
	}
	staffProfileService, err := staffprofiles.NewService(
		staffprofiles.ServiceConfig{
			Repository: staffprofiles.NewPostgresRepository(),
			Database:   db,
			Users:      userService,
			Keyring:    identityKeyring,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create staff profile service: %w", err)
	}

	reservationRepository := reservations.NewPostgresRepository()
	reservationConsumption, err := reservations.NewConsumptionSource(
		reservationRepository,
		db,
	)
	if err != nil {
		return nil, fmt.Errorf("create reservation inventory source: %w", err)
	}

	pricingService, err := pricing.NewService(
		pricing.ServiceConfig{
			Repository: pricing.NewPostgresRepository(),
			Database:   db,
			Properties: propertyService,
			Rooms:      roomService,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create pricing service: %w", err)
	}

	availabilityService, err := availability.NewService(
		availability.ServiceConfig{
			Repository:  availability.NewPostgresRepository(),
			Database:    db,
			Properties:  propertyService,
			Rooms:       roomService,
			Pricing:     pricingService,
			Consumption: reservationConsumption,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create availability service: %w", err)
	}

	reservationService, err := reservations.NewService(
		reservations.ServiceConfig{
			Repository:   reservationRepository,
			Database:     db,
			Transactions: transactions,
			Availability: availabilityService,
			Pricing:      pricingService,
			HoldDuration: cfg.Booking.HoldDuration,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create reservation service: %w", err)
	}

	roomAdapters := roomServiceAdapter{
		service: roomService,
	}
	stayService, err := stays.NewService(
		stays.ServiceConfig{
			Repository:   stays.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
			Reservations: reservationService,
			Rooms:        roomAdapters,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create stay service: %w", err)
	}

	stayAdapters := stayServiceAdapter{
		service: stayService,
	}
	housekeepingService, err := housekeeping.NewService(
		housekeeping.ServiceConfig{
			Repository:   housekeeping.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
			Rooms:        roomAdapters,
			Stays:        stayAdapters,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create housekeeping service: %w", err)
	}

	maintenanceService, err := maintenance.NewService(
		maintenance.ServiceConfig{
			Repository:   maintenance.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
			Rooms:        roomAdapters,
			Stays:        stayAdapters,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create maintenance service: %w", err)
	}

	billingAdapters := &billingDomainAdapter{
		reservations: reservationService,
		guests:       guestService,
	}
	billingService, err := billing.NewService(
		billing.ServiceConfig{
			Repository:   billing.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
			Reservations: billingAdapters,
			Stays:        stayAdapters,
			Guests:       billingAdapters,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create billing service: %w", err)
	}
	billingAdapters.billing = billingService

	paymentProviders := make([]payments.Provider, 0, 1)
	webhookVerifiers := make([]payments.WebhookVerifier, 0, 1)
	if cfg.Paystack.SecretKey != "" {
		paystack, err := paystackclient.NewClient(
			cfg.Paystack.SecretKey,
			cfg.Paystack.CallbackURL,
		)
		if err != nil {
			return nil, fmt.Errorf("create Paystack client: %w", err)
		}
		verifier, err := paystackclient.NewWebhookVerifier(
			paystack,
			cfg.Paystack.SecretKey,
		)
		if err != nil {
			return nil, fmt.Errorf("create Paystack webhook verifier: %w", err)
		}
		paymentProviders = append(paymentProviders, paystack)
		webhookVerifiers = append(webhookVerifiers, verifier)
	}
	paymentProviderRegistry, err := integrations.NewPaymentProviderRegistry(
		paymentProviders...,
	)
	if err != nil {
		return nil, fmt.Errorf("create payment provider registry: %w", err)
	}

	paymentService, err := payments.NewService(
		payments.ServiceConfig{
			Repository:    payments.NewPostgresRepository(),
			Database:      db,
			Transactions:  transactions,
			Providers:     paymentProviderRegistry,
			Guests:        billingAdapters,
			BillingReader: billingAdapters,
			BillingWriter: billingAdapters,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create payment service: %w", err)
	}

	var webhookProcessor *payments.WebhookProcessor
	if len(webhookVerifiers) > 0 {
		webhookVerifierRegistry, err := integrations.NewWebhookVerifierRegistry(
			webhookVerifiers...,
		)
		if err != nil {
			return nil, fmt.Errorf("create payment webhook verifier registry: %w", err)
		}
		webhookProcessor, err = payments.NewWebhookProcessor(
			payments.WebhookProcessorConfig{
				Service:   paymentService,
				Verifiers: webhookVerifierRegistry,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("create payment webhook processor: %w", err)
		}
	}

	var emailSenders notifications.EmailSenderResolver = unavailableEmailSenderResolver{}
	if cfg.Brevo.APIKey != "" {
		sender, err := brevoclient.NewClient(
			cfg.Brevo.APIKey,
			cfg.Brevo.SenderEmail,
			cfg.Brevo.SenderName,
		)
		if err != nil {
			return nil, fmt.Errorf("create Brevo client: %w", err)
		}
		emailSenders, err = integrations.NewEmailSenderResolver(sender)
		if err != nil {
			return nil, fmt.Errorf("create Brevo email sender resolver: %w", err)
		}
	}

	notificationService, err := notifications.NewService(
		notifications.ServiceConfig{
			Repository:   notifications.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
			Renderer:     notifications.NewGoTemplateRenderer(),
			EmailSenders: emailSenders,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create notification service: %w", err)
	}

	reportingService, err := reporting.NewService(
		reporting.ServiceConfig{
			Repository: reporting.NewPostgresRepository(),
			Database:   db,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create reporting service: %w", err)
	}

	organizationService, err := organizations.NewService(
		organizations.ServiceConfig{
			Repository:   organizations.NewPostgresRepository(),
			Database:     db,
			Transactions: transactions,
			Properties:   propertyService,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create organization service: %w", err)
	}

	registrarFactories := []func() (httpserver.RouteRegistrar, error){
		func() (httpserver.RouteRegistrar, error) {
			handler, err := organizations.NewHandler(
				organizations.HandlerConfig{
					Service: organizationService,
					Audit:   auditService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return organizations.NewRoutes(
				organizations.RoutesConfig{
					Handler:                 handler,
					AuthenticatedMiddleware: []httpserver.Middleware{trustedOrigin, authenticate},
					CreateMiddleware:        globalAccess("organization.create"),
					ReadMiddleware:          organizationAccess("organization.read"),
					ReportReadMiddleware:    organizationAccess("report.read"),
					ManageMiddleware:        organizationAccess("organization.manage"),
					MemberManageMiddleware:  organizationAccess("organization.members.manage"),
					PropertyManageMiddleware: organizationAccess(
						"organization.properties.manage",
					),
					FinancialReadMiddleware: organizationAccess(
						"reporting.financial.read",
					),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := properties.NewHandler(
				properties.HandlerConfig{
					Service: propertyService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return properties.NewRoutes(
				properties.RoutesConfig{
					Handler:          handler,
					PublicMiddleware: publicAccess,
					DirectoryMiddleware: []httpserver.Middleware{
						trustedOrigin,
						authenticate,
						propertyDirectoryScope,
					},
					CreateMiddleware: globalAccess("organization.create"),
					ReadMiddleware:   propertyRecordScopedAccess("property.read"),
					ManageMiddleware: propertyRecordScopedAccess("property.manage"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := rooms.NewHandler(
				rooms.HandlerConfig{
					Service: roomService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return rooms.NewRoutes(
				rooms.RoutesConfig{
					Handler:                     handler,
					PublicMiddleware:            publicAccess,
					ReadMiddleware:              propertyScopedAccess("room.read"),
					ManageMiddleware:            propertyScopedAccess("room.manage"),
					OperationalStatusMiddleware: propertyScopedAccess("room.status.update"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := availability.NewHandler(
				availability.HandlerConfig{
					Service: availabilityService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return availability.NewRoutes(
				availability.RoutesConfig{
					Handler:          handler,
					PublicMiddleware: publicAccess,
					ReadMiddleware:   propertyScopedAccess("availability.read"),
					ManageMiddleware: propertyScopedAccess("availability.manage"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := pricing.NewHandler(
				pricing.HandlerConfig{
					Service: pricingService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return pricing.NewRoutes(
				pricing.RoutesConfig{
					Handler:          handler,
					PublicMiddleware: publicAccess,
					ReadMiddleware:   propertyScopedAccess("rate.read"),
					ManageMiddleware: propertyScopedAccess("rate.manage"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := reservations.NewHandler(
				reservations.HandlerConfig{
					Service: reservationService,
					Checkout: reservationPaymentWorkflow{
						db: db, reservations: reservationService, payments: paymentService,
					},
					Logger: logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return reservations.NewRoutes(
				reservations.RoutesConfig{
					Handler:                handler,
					PublicCreateMiddleware: publicAccess,
					GuestLookupMiddleware:  propertyScopedAccess("reservation.read"),
					ReadMiddleware:         propertyScopedAccess("reservation.read"),
					ManageMiddleware:       propertyScopedAccess("reservation.create"),
					CreateMiddleware:       propertyScopedAccess("reservation.create"),
					UpdateMiddleware:       propertyScopedAccess("reservation.update"),
					CancelMiddleware:       propertyScopedAccess("reservation.cancel"),
					DeleteMiddleware:       propertyScopedAccess("reservation.cancel"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := guests.NewHandler(
				guests.HandlerConfig{
					Service:         guestService,
					IdentityService: guestIdentityService,
					AuditService:    auditService,
					Logger:          logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return guests.NewRoutes(
				guests.RoutesConfig{
					Handler:                  handler,
					ReadMiddleware:           propertyScopedAccess("guest.read"),
					ManageMiddleware:         propertyScopedAccess("guest.update"),
					ProfileMiddleware:        propertyScopedAccess("guest.read"),
					IdentityReadMiddleware:   propertyScopedAccess("guest.identity.read"),
					IdentityManageMiddleware: propertyScopedAccess("guest.identity.manage"),
					IdentityExportMiddleware: propertyScopedAccess("guest.identity.export"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := stays.NewHandler(
				stays.HandlerConfig{
					Service: stayService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return stays.NewRoutes(
				stays.RoutesConfig{
					Handler:           handler,
					ReadMiddleware:    propertyScopedAccess("reservation.read"),
					ManageMiddleware:  propertyScopedAccess("stay.check_in"),
					CheckInMiddleware: propertyScopedAccess("stay.check_in"),
					CheckOutMiddleware: propertyScopedAccess(
						"stay.check_out",
					),
					ProfileMiddleware: propertyScopedAccess("reservation.read"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := housekeeping.NewHandler(
				housekeeping.HandlerConfig{
					Service: housekeepingService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return housekeeping.NewRoutes(
				housekeeping.RoutesConfig{
					Handler:                handler,
					ReadMiddleware:         propertyScopedAccess("housekeeping.read"),
					TaskListReadMiddleware: propertyScopedAccess("housekeeping.team.read"),
					StateManageMiddleware:  propertyScopedAccess("housekeeping.update"),
					TaskManageMiddleware:   propertyScopedAccess("housekeeping.update"),
					ReadinessMiddleware:    propertyScopedAccess("room.read"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := maintenance.NewHandler(
				maintenance.HandlerConfig{
					Service: maintenanceService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return maintenance.NewRoutes(
				maintenance.RoutesConfig{
					Handler:                   handler,
					ReadMiddleware:            propertyScopedAccess("maintenance.read"),
					StateManageMiddleware:     propertyScopedAccess("maintenance.manage"),
					WorkOrderManageMiddleware: propertyScopedAccess("maintenance.manage"),
					ReadinessMiddleware:       propertyScopedAccess("room.read"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := billing.NewHandler(
				billing.HandlerConfig{
					Service: billingService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return billing.NewRoutes(
				billing.RoutesConfig{
					Handler:                     handler,
					ReadMiddleware:              propertyScopedAccess("invoice.read"),
					InvoiceManageMiddleware:     propertyScopedAccess("invoice.issue"),
					StructureMiddleware:         propertyScopedAccess("invoice.issue"),
					LifecycleMiddleware:         propertyScopedAccess("invoice.issue"),
					PaymentAllocationMiddleware: propertyScopedAccess("payment.record"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := payments.NewHandler(
				payments.HandlerConfig{
					Service:                paymentService,
					PaymentRequestNotifier: notificationService,
					ReservationConfirmer: reservationPaymentConfirmer{
						service:       reservationService,
						notifications: notificationService,
						properties:    propertyService,
					},
					ReservationPaymentLinkCreator: reservationPaymentWorkflow{
						db:           db,
						reservations: reservationService,
						payments:     paymentService,
					},
					WebhookProcessor: webhookProcessor,
					Logger:           logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return payments.NewRoutes(
				payments.RoutesConfig{
					Handler:              handler,
					ReadMiddleware:       propertyScopedAccess("payment.read"),
					ManageMiddleware:     propertyScopedAccess("payment.record"),
					LifecycleMiddleware:  propertyScopedAccess("payment.record"),
					ProviderMiddleware:   propertyScopedAccess("payment.record"),
					AllocationMiddleware: propertyScopedAccess("payment.record"),
					RefundMiddleware:     propertyScopedAccess("payment.refund"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := notifications.NewHandler(
				notifications.HandlerConfig{
					Service: notificationService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return notifications.NewRoutes(
				notifications.RoutesConfig{
					Handler:                  handler,
					ReadMiddleware:           propertyScopedAccess("notifications.read"),
					ManageMiddleware:         propertyScopedAccess("notifications.manage"),
					TemplateMiddleware:       propertyScopedAccess("notifications.templates.manage"),
					SystemTemplateMiddleware: globalAccess("notifications.system_templates.manage"),
					WorkerMiddleware:         globalAccess("notifications.delivery.manage"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := users.NewHandler(
				users.HandlerConfig{
					Service: userService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return users.NewRoutes(
				users.RoutesConfig{
					Handler:          handler,
					ReadMiddleware:   globalAccess("staff.read"),
					ManageMiddleware: globalAccess("staff.manage"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			return dining.NewHandler(
				db, propertyService, logger, publicAccess, propertyScopedAccess("dining.menu.manage"),
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			return websiteimages.NewHandler(
				db, logger, publicAccess,
				[]httpserver.Middleware{trustedOrigin, authenticate},
				organizationAccess("website.images.manage"),
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := staffprofiles.NewHandler(
				staffprofiles.HandlerConfig{
					Service: staffProfileService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return staffprofiles.NewRoutes(
				staffprofiles.RoutesConfig{
					Handler:             handler,
					ReadMiddleware:      organizationAccess("staff.profile.read"),
					ManageMiddleware:    organizationAccess("staff.profile.manage"),
					SensitiveMiddleware: organizationAccess("staff.profile.sensitive.read"),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := reporting.NewHandler(
				reporting.HandlerConfig{
					Service:     reportingService,
					Permissions: permissionChecker,
					Logger:      logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return reporting.NewRoutes(
				reporting.RoutesConfig{
					Handler:             handler,
					ReadMiddleware:      propertyScopedAccess("report.read"),
					DashboardMiddleware: propertyScopedAccess("dashboard.read"),
					FinancialMiddleware: propertyScopedAccess(
						"reporting.financial.read",
					),
				},
			)
		},
		func() (httpserver.RouteRegistrar, error) {
			handler, err := audit.NewHandler(
				audit.HandlerConfig{
					Service: auditService,
					Logger:  logger,
				},
			)
			if err != nil {
				return nil, err
			}
			return audit.NewRoutes(
				audit.RoutesConfig{
					Handler: handler,
					PropertyReadMiddleware: propertyScopedAccess(
						"audit.read",
					),
					SystemReadMiddleware: globalAccess("audit.read"),
					RecordMiddleware:     globalAccess("audit.event.record"),
				},
			)
		},
	}

	for _, newRegistrar := range registrarFactories {
		registrar, err := newRegistrar()
		if err != nil {
			return nil, fmt.Errorf("create API route registrar: %w", err)
		}
		registrars = append(registrars, registrar)
	}

	return registrars, nil
}

type unavailablePaymentProviderRegistry struct{}

func (unavailablePaymentProviderRegistry) Get(
	provider string,
) (payments.Provider, error) {
	return nil, fmt.Errorf(
		"payment provider %q is not configured",
		provider,
	)
}

type unavailableEmailSenderResolver struct{}

func (unavailableEmailSenderResolver) ResolveEmailSender(
	context.Context,
	notifications.Notification,
) (notifications.EmailSender, error) {
	return nil, errors.New(
		"notification email delivery is not configured",
	)
}
