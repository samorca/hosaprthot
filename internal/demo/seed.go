package demo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
)

const (
	showcasePropertyName = "Gold Crown Demo Showcase"
	showcasePropertySlug = "gold-crown-demo-showcase"
	showcaseSeedKey      = "platform-showcase-v1"
	apartmentSeedKey     = "platform-showcase-apartment-v1"
	diningSeedKey        = "platform-showcase-dining-v1"
)

type SeedResult struct {
	PropertyID identifiers.ID
	Seeded     bool
}

type property struct {
	id       identifiers.ID
	timezone string
	currency string
}

type seeder struct {
	ctx      context.Context
	db       database.Querier
	property property
	now      time.Time
	today    time.Time
}

func SeedShowcase(
	ctx context.Context,
	db database.Querier,
	transactions database.TransactionManager,
) (SeedResult, error) {
	if db == nil {
		return SeedResult{}, errors.New("demo seed database must not be nil")
	}
	if transactions == nil {
		return SeedResult{}, errors.New("demo seed transaction manager must not be nil")
	}

	var result SeedResult
	err := transactions.WithinTransaction(ctx, func(tx database.Querier) error {
		demoProperty, err := getOrCreateProperty(ctx, tx)
		if err != nil {
			return err
		}
		result.PropertyID = demoProperty.id

		if _, err := tx.Exec(
			ctx,
			`
				INSERT INTO organization_properties (
					organization_id,
					property_id
				)
				SELECT id, $1
				FROM organizations
				WHERE slug = 'gold-crown-intl'
				ON CONFLICT (property_id) DO NOTHING
			`,
			demoProperty.id.String(),
		); err != nil {
			return fmt.Errorf("link demo property to the default organization: %w", err)
		}

		var organizationSlug string
		err = tx.QueryRow(
			ctx,
			`
				SELECT o.slug
				FROM organization_properties op
				JOIN organizations o ON o.id = op.organization_id
				WHERE op.property_id = $1
			`,
			demoProperty.id.String(),
		).Scan(&organizationSlug)
		if err != nil {
			return fmt.Errorf("verify demo property organization: %w", err)
		}
		if organizationSlug != "gold-crown-intl" {
			return fmt.Errorf(
				"demo property is already linked to organization %q",
				organizationSlug,
			)
		}

		var seededAt time.Time
		err = tx.QueryRow(
			ctx,
			`
				SELECT seeded_at
				FROM demo_seed_runs
				WHERE seed_key = $1
				  AND property_id = $2
			`,
			showcaseSeedKey,
			demoProperty.id.String(),
		).Scan(&seededAt)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("check demo seed marker: %w", err)
		}
		needsInitialSeed := errors.Is(err, pgx.ErrNoRows)

		location, err := time.LoadLocation(demoProperty.timezone)
		if err != nil {
			return fmt.Errorf("load demo property timezone: %w", err)
		}
		now := time.Now().UTC()
		todayLocal := now.In(location)
		today := time.Date(
			todayLocal.Year(),
			todayLocal.Month(),
			todayLocal.Day(),
			0,
			0,
			0,
			0,
			location,
		)
		seed := seeder{
			ctx:      ctx,
			db:       tx,
			property: demoProperty,
			now:      now,
			today:    today,
		}

		if needsInitialSeed {
			if err := seed.populate(); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO demo_seed_runs (seed_key, property_id) VALUES ($1, $2)
			`, showcaseSeedKey, demoProperty.id.String()); err != nil {
				return fmt.Errorf("record demo seed completion: %w", err)
			}
			result.Seeded = true
		}
		var apartmentSeeded bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM demo_seed_runs WHERE seed_key = $1 AND property_id = $2)
		`, apartmentSeedKey, demoProperty.id.String()).Scan(&apartmentSeeded); err != nil {
			return fmt.Errorf("check demo apartment seed: %w", err)
		}
		if !apartmentSeeded {
			if err := seed.seedApartment(); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO demo_seed_runs (seed_key, property_id) VALUES ($1, $2)
			`, apartmentSeedKey, demoProperty.id.String()); err != nil {
				return fmt.Errorf("record demo apartment seed completion: %w", err)
			}
			result.Seeded = true
		}
		var diningSeeded bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM demo_seed_runs WHERE seed_key = $1 AND property_id = $2)
		`, diningSeedKey, demoProperty.id.String()).Scan(&diningSeeded); err != nil {
			return fmt.Errorf("check demo dining seed: %w", err)
		}
		if !diningSeeded {
			if err := seed.seedDining(); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO demo_seed_runs (seed_key, property_id) VALUES ($1, $2)
			`, diningSeedKey, demoProperty.id.String()); err != nil {
				return fmt.Errorf("record demo dining seed completion: %w", err)
			}
			result.Seeded = true
		}
		return nil
	})
	if err != nil {
		return SeedResult{}, err
	}
	return result, nil
}

func (s *seeder) seedDining() error {
	items := []struct {
		name, category, description string
		price                       int64
	}{
		{"Garden breakfast", "Breakfast", "A sample breakfast with seasonal ingredients.", 14500},
		{"Grilled chicken plate", "Mains", "A sample grilled chicken plate with vegetables.", 19500},
		{"Seasonal fruit", "Dessert", "A sample selection of seasonal fruit.", 8500},
	}
	for _, item := range items {
		id, err := identifiers.New()
		if err != nil {
			return fmt.Errorf("generate demo menu item ID: %w", err)
		}
		if _, err := s.db.Exec(s.ctx, `INSERT INTO dining_menu_items
			(id, property_id, name, category, description, currency, price_minor, available)
			VALUES ($1, $2, $3, $4, $5, $6, $7, true)`,
			id.String(), s.property.id.String(), item.name, item.category, item.description, s.property.currency, item.price); err != nil {
			return fmt.Errorf("seed demo dining item: %w", err)
		}
	}
	return nil
}

func (s *seeder) seedApartment() error {
	roomTypeID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo apartment room type ID: %w", err)
	}
	if _, err := s.db.Exec(s.ctx, `
		INSERT INTO room_types (id, property_id, name, code, description, max_occupancy,
			max_adults, max_children, bed_type, bed_count, size_value, size_unit, public_visible, sort_order)
		VALUES ($1, $2, 'Showcase Apartment', 'showcase-apartment',
			'Illustrative apartment with space to relax on a longer stay.',
			4, 2, 2, 'Queen', 1, 65, 'SQM', true, 3)
	`, roomTypeID.String(), s.property.id.String()); err != nil {
		return fmt.Errorf("seed demo apartment type: %w", err)
	}
	for _, number := range []string{"401", "402"} {
		id, err := identifiers.New()
		if err != nil {
			return fmt.Errorf("generate demo apartment ID: %w", err)
		}
		if _, err := s.db.Exec(s.ctx, `
			INSERT INTO rooms (id, property_id, room_type_id, number, name, floor, building, notes)
			VALUES ($1, $2, $3, $4, $5, '4', 'Main building', 'Illustrative demo apartment.')
		`, id.String(), s.property.id.String(), roomTypeID.String(), number, "Demo apartment "+number); err != nil {
			return fmt.Errorf("seed demo apartment %s: %w", number, err)
		}
	}
	rateID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo apartment rate ID: %w", err)
	}
	tag, err := s.db.Exec(s.ctx, `
		INSERT INTO room_type_rates (id, property_id, room_type_id, rate_plan_id,
			start_date, end_date, nightly_rate, currency, included_adults, included_children)
		SELECT $1::varchar, property_id, $3::varchar, id, $4::date, $5::date, 2200, currency, 2, 0
		FROM rate_plans
		WHERE property_id = $2 AND code = 'showcase-flexible' AND deleted_at IS NULL
	`, rateID.String(), s.property.id.String(), roomTypeID.String(), s.today.AddDate(-1, 0, 0), s.today.AddDate(2, 0, 0))
	if err != nil {
		return fmt.Errorf("seed demo apartment rate: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("demo apartment requires the showcase flexible rate plan")
	}
	return nil
}

func getOrCreateProperty(
	ctx context.Context,
	db database.Querier,
) (property, error) {
	id, err := identifiers.New()
	if err != nil {
		return property{}, fmt.Errorf("generate demo property ID: %w", err)
	}
	if _, err := db.Exec(
		ctx,
		`
			INSERT INTO properties (
				id,
				name,
				slug,
				description,
				city,
				country_code,
				timezone,
				currency,
				public_visible
			)
			VALUES (
				$1,
				$2,
				$3,
				'A development-only sample hotel with mock operational data.',
				'Johannesburg',
				'ZA',
				'Africa/Johannesburg',
				'ZAR',
				true
			)
			ON CONFLICT (slug) DO NOTHING
		`,
		id.String(),
		showcasePropertyName,
		showcasePropertySlug,
	); err != nil {
		return property{}, fmt.Errorf("create demo property: %w", err)
	}

	var (
		propertyID string
		name       string
		timezone   string
		currency   string
		status     string
		deleted    bool
	)
	if err := db.QueryRow(
		ctx,
		`
			SELECT id, name, timezone, currency, status, deleted_at IS NOT NULL
			FROM properties
			WHERE slug = $1
			FOR UPDATE
		`,
		showcasePropertySlug,
	).Scan(&propertyID, &name, &timezone, &currency, &status, &deleted); err != nil {
		return property{}, fmt.Errorf("load demo property: %w", err)
	}
	if name != showcasePropertyName || status != "ACTIVE" || deleted {
		return property{}, errors.New(
			"demo property slug exists with unexpected name or lifecycle state",
		)
	}
	parsedID, err := identifiers.Parse(propertyID)
	if err != nil {
		return property{}, fmt.Errorf("parse demo property ID: %w", err)
	}
	return property{
		id:       parsedID,
		timezone: timezone,
		currency: currency,
	}, nil
}

func (s *seeder) populate() error {
	roomTypes, err := s.seedRoomTypes()
	if err != nil {
		return err
	}
	amenities, err := s.seedRoomAmenities()
	if err != nil {
		return err
	}
	if err := s.seedPropertyAmenities(); err != nil {
		return err
	}
	if err := s.assignAmenities(roomTypes, amenities); err != nil {
		return err
	}
	ratePlanID, err := s.seedRates(roomTypes)
	if err != nil {
		return err
	}
	rooms, err := s.seedRooms(roomTypes)
	if err != nil {
		return err
	}
	guests, err := s.seedGuests()
	if err != nil {
		return err
	}
	reservations, err := s.seedReservations(roomTypes, ratePlanID, guests)
	if err != nil {
		return err
	}
	stays, err := s.seedStays(roomTypes, rooms, guests, reservations)
	if err != nil {
		return err
	}
	if err := s.seedHousekeeping(rooms, stays); err != nil {
		return err
	}
	if err := s.seedMaintenance(rooms); err != nil {
		return err
	}
	if err := s.seedAvailability(roomTypes); err != nil {
		return err
	}
	if err := s.seedBilling(guests, reservations, stays); err != nil {
		return err
	}
	return nil
}

type roomTypeSeed struct {
	id   identifiers.ID
	code string
	name string
	rate int64
}

func (s *seeder) seedRoomTypes() (map[string]roomTypeSeed, error) {
	definitions := []struct {
		code, name, description, bed string
		bedCount, maxOccupancy       int
		maxAdults, maxChildren       int
		size                         float64
		rate                         int64
	}{
		{"classic-queen", "Classic Queen", "Comfortable room for short city stays.", "Queen", 1, 2, 2, 1, 28, 1250},
		{"deluxe-king", "Deluxe King", "Spacious room with a king bed and work area.", "King", 1, 3, 2, 2, 36, 1850},
		{"executive-suite", "Executive Suite", "Separate lounge and generous space for families.", "King", 1, 4, 2, 2, 54, 2600},
	}
	result := make(map[string]roomTypeSeed, len(definitions))
	for index, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return nil, fmt.Errorf("generate %s room type ID: %w", definition.code, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO room_types (
					id, property_id, name, code, description,
					max_occupancy, max_adults, max_children,
					bed_type, bed_count, size_value, size_unit,
					public_visible, sort_order
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'SQM', true, $12)
			`,
			id.String(),
			s.property.id.String(),
			definition.name,
			definition.code,
			definition.description,
			definition.maxOccupancy,
			definition.maxAdults,
			definition.maxChildren,
			definition.bed,
			definition.bedCount,
			definition.size,
			index,
		); err != nil {
			return nil, fmt.Errorf("seed %s room type: %w", definition.code, err)
		}
		result[definition.code] = roomTypeSeed{
			id:   id,
			code: definition.code,
			name: definition.name,
			rate: definition.rate,
		}
	}
	return result, nil
}

type amenitySeed struct {
	id   identifiers.ID
	code string
	name string
}

func (s *seeder) seedRoomAmenities() (map[string]amenitySeed, error) {
	definitions := []amenitySeed{
		{code: "wifi", name: "Complimentary Wi-Fi"},
		{code: "air-conditioning", name: "Air conditioning"},
		{code: "smart-tv", name: "Smart television"},
		{code: "work-desk", name: "Work desk"},
		{code: "minibar", name: "Minibar"},
	}
	result := make(map[string]amenitySeed, len(definitions))
	for _, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return nil, fmt.Errorf("generate %s amenity ID: %w", definition.code, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO room_amenities (id, property_id, name, code, public_visible)
				VALUES ($1, $2, $3, $4, true)
			`,
			id.String(),
			s.property.id.String(),
			definition.name,
			definition.code,
		); err != nil {
			return nil, fmt.Errorf("seed %s room amenity: %w", definition.code, err)
		}
		definition.id = id
		result[definition.code] = definition
	}
	return result, nil
}

func (s *seeder) seedPropertyAmenities() error {
	definitions := []struct {
		name, code, description string
	}{
		{"Swimming pool", "swimming-pool", "Outdoor pool and sun deck."},
		{"Fitness room", "fitness-room", "Cardio and strength equipment."},
		{"Restaurant", "restaurant", "All-day dining and breakfast service."},
		{"Secure parking", "secure-parking", "On-site monitored guest parking."},
	}
	for _, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return fmt.Errorf("generate %s property amenity ID: %w", definition.code, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO property_amenities (
					id, property_id, name, code, description, public_visible
				)
				VALUES ($1, $2, $3, $4, $5, true)
			`,
			id.String(),
			s.property.id.String(),
			definition.name,
			definition.code,
			definition.description,
		); err != nil {
			return fmt.Errorf("seed %s property amenity: %w", definition.code, err)
		}
	}
	return nil
}

func (s *seeder) assignAmenities(
	roomTypes map[string]roomTypeSeed,
	amenities map[string]amenitySeed,
) error {
	assignments := map[string][]string{
		"classic-queen":   {"wifi", "air-conditioning", "smart-tv"},
		"deluxe-king":     {"wifi", "air-conditioning", "smart-tv", "work-desk", "minibar"},
		"executive-suite": {"wifi", "air-conditioning", "smart-tv", "work-desk", "minibar"},
	}
	for roomTypeCode, amenityCodes := range assignments {
		for _, amenityCode := range amenityCodes {
			if _, err := s.db.Exec(
				s.ctx,
				`
					INSERT INTO room_type_amenities (
						property_id, room_type_id, amenity_id
					)
					VALUES ($1, $2, $3)
				`,
				s.property.id.String(),
				roomTypes[roomTypeCode].id.String(),
				amenities[amenityCode].id.String(),
			); err != nil {
				return fmt.Errorf(
					"assign %s amenity to %s room type: %w",
					amenityCode,
					roomTypeCode,
					err,
				)
			}
		}
	}
	return nil
}

func (s *seeder) seedRates(
	roomTypes map[string]roomTypeSeed,
) (identifiers.ID, error) {
	ratePlanID, err := identifiers.New()
	if err != nil {
		return "", fmt.Errorf("generate demo rate plan ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO rate_plans (
				id, property_id, name, code, description, currency,
				breakfast_included, refundable, cancellation_policy,
				public_visible, sort_order
			)
			VALUES (
				$1, $2, 'Showcase Flexible', 'showcase-flexible',
				'Sample refundable rate for local development.', $3,
				true, true, 'Free cancellation up to 24 hours before arrival.',
				true, 0
			)
		`,
		ratePlanID.String(),
		s.property.id.String(),
		s.property.currency,
	); err != nil {
		return "", fmt.Errorf("seed demo rate plan: %w", err)
	}
	startDate := s.today.AddDate(-1, 0, 0)
	endDate := s.today.AddDate(2, 0, 0)
	for _, roomType := range roomTypes {
		id, err := identifiers.New()
		if err != nil {
			return "", fmt.Errorf("generate %s rate ID: %w", roomType.code, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO room_type_rates (
					id, property_id, room_type_id, rate_plan_id,
					start_date, end_date, nightly_rate, currency,
					included_adults, included_children
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 2, 0)
			`,
			id.String(),
			s.property.id.String(),
			roomType.id.String(),
			ratePlanID.String(),
			startDate,
			endDate,
			roomType.rate,
			s.property.currency,
		); err != nil {
			return "", fmt.Errorf("seed %s nightly rate: %w", roomType.code, err)
		}
	}
	return ratePlanID, nil
}

type roomSeed struct {
	id          identifiers.ID
	number      string
	roomType    string
	operational string
	floor       string
}

func (s *seeder) seedRooms(
	roomTypes map[string]roomTypeSeed,
) (map[string]roomSeed, error) {
	definitions := []roomSeed{
		{number: "101", roomType: "classic-queen", operational: "AVAILABLE", floor: "1"},
		{number: "102", roomType: "classic-queen", operational: "OCCUPIED", floor: "1"},
		{number: "201", roomType: "deluxe-king", operational: "DIRTY", floor: "2"},
		{number: "202", roomType: "deluxe-king", operational: "CLEANING", floor: "2"},
		{number: "301", roomType: "executive-suite", operational: "INSPECTING", floor: "3"},
		{number: "302", roomType: "executive-suite", operational: "OUT_OF_ORDER", floor: "3"},
	}
	result := make(map[string]roomSeed, len(definitions))
	for _, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return nil, fmt.Errorf("generate room %s ID: %w", definition.number, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO rooms (
					id, property_id, room_type_id, number, name,
					floor, building, operational_status, notes
				)
				VALUES ($1, $2, $3, $4, $5, $6, 'Main building', $7, $8)
			`,
			id.String(),
			s.property.id.String(),
			roomTypes[definition.roomType].id.String(),
			definition.number,
			"Demo room "+definition.number,
			definition.floor,
			definition.operational,
			"Development showcase room; mock data.",
		); err != nil {
			return nil, fmt.Errorf("seed room %s: %w", definition.number, err)
		}
		definition.id = id
		result[definition.number] = definition
	}
	return result, nil
}

type guestSeed struct {
	id        identifiers.ID
	firstName string
	lastName  string
	email     string
}

func (s *seeder) seedGuests() (map[string]guestSeed, error) {
	definitions := []guestSeed{
		{firstName: "Amina", lastName: "Demo", email: "amina.demo@example.test"},
		{firstName: "Thabo", lastName: "Sample", email: "thabo.sample@example.test"},
		{firstName: "Lerato", lastName: "Showcase", email: "lerato.showcase@example.test"},
	}
	result := make(map[string]guestSeed, len(definitions))
	for index, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return nil, fmt.Errorf("generate demo guest ID: %w", err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO guests (
					id, property_id, first_name, last_name, email,
					preferred_language, notes
				)
				VALUES ($1, $2, $3, $4, $5, 'en', 'Fictional development showcase guest.')
			`,
			id.String(),
			s.property.id.String(),
			definition.firstName,
			definition.lastName,
			definition.email,
		); err != nil {
			return nil, fmt.Errorf("seed demo guest %d: %w", index+1, err)
		}
		definition.id = id
		result[definition.email] = definition
	}
	return result, nil
}

type reservationSeed struct {
	id            identifiers.ID
	code          string
	status        string
	roomType      string
	guest         string
	checkIn       time.Time
	checkOut      time.Time
	rate          int64
	adults        int
	children      int
	accommodation int64
}

func (s *seeder) seedReservations(
	roomTypes map[string]roomTypeSeed,
	ratePlanID identifiers.ID,
	guests map[string]guestSeed,
) (map[string]reservationSeed, error) {
	definitions := []reservationSeed{
		{code: "DEMO-CHECKED-IN", status: "CONFIRMED", roomType: "classic-queen", guest: "thabo.sample@example.test", checkIn: s.today.AddDate(0, 0, -1), checkOut: s.today.AddDate(0, 0, 1), rate: 1250, adults: 2},
		{code: "DEMO-CHECKED-OUT", status: "CONFIRMED", roomType: "deluxe-king", guest: "lerato.showcase@example.test", checkIn: s.today.AddDate(0, 0, -4), checkOut: s.today.AddDate(0, 0, -2), rate: 1850, adults: 2},
		{code: "DEMO-ARRIVING", status: "CONFIRMED", roomType: "deluxe-king", guest: "amina.demo@example.test", checkIn: s.today.AddDate(0, 0, 2), checkOut: s.today.AddDate(0, 0, 4), rate: 1850, adults: 2},
		{code: "DEMO-PENDING", status: "PENDING", roomType: "executive-suite", guest: "amina.demo@example.test", checkIn: s.today.AddDate(0, 0, 6), checkOut: s.today.AddDate(0, 0, 8), rate: 2600, adults: 2, children: 1},
		{code: "DEMO-CANCELLED", status: "CANCELLED", roomType: "classic-queen", guest: "lerato.showcase@example.test", checkIn: s.today.AddDate(0, 0, 12), checkOut: s.today.AddDate(0, 0, 14), rate: 1250, adults: 1},
	}
	result := make(map[string]reservationSeed, len(definitions))
	for _, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return nil, fmt.Errorf("generate %s reservation ID: %w", definition.code, err)
		}
		nights := int(definition.checkOut.Sub(definition.checkIn).Hours() / 24)
		total := definition.rate * int64(nights)
		guest := guests[definition.guest]
		var confirmedAt, cancelledAt any
		var cancellationReason any
		if definition.status == "CONFIRMED" {
			confirmedAt = s.now
		}
		if definition.status == "CANCELLED" {
			cancelledAt = s.now
			cancellationReason = "Demo cancellation example"
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO reservations (
					id, property_id, room_type_id, rate_plan_id,
					confirmation_code, status, check_in_date, check_out_date,
					adults, children, guest_id, guest_first_name, guest_last_name,
					guest_email, currency, accommodation_total, source,
					created_at, updated_at, confirmed_at, cancelled_at,
					cancellation_reason
				)
				VALUES (
					$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
					$13, $14, $15, $16, 'STAFF', $17, $17, $18, $19, $20
				)
			`,
			id.String(),
			s.property.id.String(),
			roomTypes[definition.roomType].id.String(),
			ratePlanID.String(),
			definition.code,
			definition.status,
			definition.checkIn,
			definition.checkOut,
			definition.adults,
			definition.children,
			guest.id.String(),
			guest.firstName,
			guest.lastName,
			guest.email,
			s.property.currency,
			total,
			s.now,
			confirmedAt,
			cancelledAt,
			cancellationReason,
		); err != nil {
			return nil, fmt.Errorf("seed %s reservation: %w", definition.code, err)
		}
		definition.id = id
		definition.accommodation = total
		if definition.status != "CANCELLED" {
			for night := definition.checkIn; night.Before(definition.checkOut); night = night.AddDate(0, 0, 1) {
				if _, err := s.db.Exec(
					s.ctx,
					`
						INSERT INTO reservation_nights (
							reservation_id, property_id, room_type_id, stay_date, units
						)
						VALUES ($1, $2, $3, $4, 1)
					`,
					id.String(),
					s.property.id.String(),
					roomTypes[definition.roomType].id.String(),
					night,
				); err != nil {
					return nil, fmt.Errorf("seed %s inventory night: %w", definition.code, err)
				}
				if _, err := s.db.Exec(
					s.ctx,
					`
						INSERT INTO reservation_price_nights (
							reservation_id, property_id, stay_date, currency,
							base_rate, occupancy_supplement, total
						)
						VALUES ($1, $2, $3, $4, $5, 0, $5)
					`,
					id.String(),
					s.property.id.String(),
					night,
					s.property.currency,
					definition.rate,
				); err != nil {
					return nil, fmt.Errorf("seed %s price night: %w", definition.code, err)
				}
			}
		}
		result[definition.code] = definition
	}
	return result, nil
}

type staySeed struct {
	id identifiers.ID
}

func (s *seeder) seedStays(
	roomTypes map[string]roomTypeSeed,
	rooms map[string]roomSeed,
	guests map[string]guestSeed,
	reservations map[string]reservationSeed,
) (map[string]staySeed, error) {
	current := reservations["DEMO-CHECKED-IN"]
	past := reservations["DEMO-CHECKED-OUT"]
	arriving := reservations["DEMO-ARRIVING"]
	definitions := []struct {
		key, status, roomNumber, guestEmail, reservationCode string
		actualCheckIn, actualCheckOut                        any
	}{
		{"current", "CHECKED_IN", "102", "thabo.sample@example.test", current.code, s.now.Add(-24 * time.Hour), nil},
		{"past", "CHECKED_OUT", "201", "lerato.showcase@example.test", past.code, s.now.AddDate(0, 0, -4), s.now.AddDate(0, 0, -2)},
		{"expected", "EXPECTED", "", "amina.demo@example.test", arriving.code, nil, nil},
	}
	result := make(map[string]staySeed, len(definitions))
	for _, definition := range definitions {
		id, err := identifiers.New()
		if err != nil {
			return nil, fmt.Errorf("generate %s demo stay ID: %w", definition.key, err)
		}
		reservation := reservations[definition.reservationCode]
		var roomID any
		if definition.roomNumber != "" {
			roomID = rooms[definition.roomNumber].id.String()
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO stays (
					id, property_id, reservation_id, room_type_id, room_id,
					status, scheduled_check_in, scheduled_check_out,
					actual_check_in, actual_check_out, guest_id, notes
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			`,
			id.String(),
			s.property.id.String(),
			reservation.id.String(),
			roomTypes[reservation.roomType].id.String(),
			roomID,
			definition.status,
			reservation.checkIn,
			reservation.checkOut,
			definition.actualCheckIn,
			definition.actualCheckOut,
			guests[definition.guestEmail].id.String(),
			"Development showcase stay.",
		); err != nil {
			return nil, fmt.Errorf("seed %s demo stay: %w", definition.key, err)
		}
		result[definition.key] = staySeed{id: id}
	}
	return result, nil
}

func (s *seeder) seedHousekeeping(
	rooms map[string]roomSeed,
	stays map[string]staySeed,
) error {
	states := map[string]struct {
		status string
		start  any
		clean  any
		check  any
	}{
		"101": {"CLEAN", nil, s.now.Add(-4 * time.Hour), s.now.Add(-3 * time.Hour)},
		"102": {"CLEAN", nil, s.now.Add(-24 * time.Hour), s.now.Add(-23 * time.Hour)},
		"201": {"DIRTY", nil, nil, nil},
		"202": {"CLEANING", s.now.Add(-20 * time.Minute), nil, nil},
		"301": {"INSPECTION_REQUIRED", nil, s.now.Add(-30 * time.Minute), nil},
		"302": {"DIRTY", nil, nil, nil},
	}
	for number, state := range states {
		id, err := identifiers.New()
		if err != nil {
			return fmt.Errorf("generate housekeeping state for room %s: %w", number, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO housekeeping_room_states (
					id, property_id, room_id, status, notes,
					started_at, cleaned_at, inspected_at
				)
				VALUES ($1, $2, $3, $4, 'Demo housekeeping state.', $5, $6, $7)
			`,
			id.String(),
			s.property.id.String(),
			rooms[number].id.String(),
			state.status,
			state.start,
			state.clean,
			state.check,
		); err != nil {
			return fmt.Errorf("seed housekeeping state for room %s: %w", number, err)
		}
	}

	tasks := []struct {
		number, status, taskType, notes string
		stayID                          any
		started, completed              any
	}{
		{"201", "OPEN", "TURNOVER", "Demo turnover task after checkout.", stays["past"].id.String(), nil, nil},
		{"202", "IN_PROGRESS", "DEEP_CLEAN", "Demo deep-clean task currently in progress.", nil, s.now.Add(-20 * time.Minute), nil},
		{"301", "OPEN", "INSPECTION", "Demo inspection required before the room is released.", nil, nil, nil},
		{"101", "COMPLETED", "SERVICE", "Completed demo room-service task.", nil, s.now.Add(-5 * time.Hour), s.now.Add(-4 * time.Hour)},
	}
	for _, task := range tasks {
		id, err := identifiers.New()
		if err != nil {
			return fmt.Errorf("generate housekeeping task for room %s: %w", task.number, err)
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO housekeeping_tasks (
					id, property_id, room_id, status, task_type, stay_id, notes,
					started_at, completed_at
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`,
			id.String(),
			s.property.id.String(),
			rooms[task.number].id.String(),
			task.status,
			task.taskType,
			task.stayID,
			task.notes,
			task.started,
			task.completed,
		); err != nil {
			return fmt.Errorf("seed housekeeping task for room %s: %w", task.number, err)
		}
	}
	return nil
}

func (s *seeder) seedMaintenance(rooms map[string]roomSeed) error {
	for number, room := range rooms {
		id, err := identifiers.New()
		if err != nil {
			return fmt.Errorf("generate maintenance state for room %s: %w", number, err)
		}
		status := "AVAILABLE"
		var blockedAt, expectedReturn any
		var reason any
		if number == "302" {
			status = "OUT_OF_ORDER"
			blockedAt = s.now.Add(-2 * time.Hour)
			expectedReturn = s.now.Add(48 * time.Hour)
			reason = "Demo maintenance repair; room is temporarily blocked."
		}
		if _, err := s.db.Exec(
			s.ctx,
			`
				INSERT INTO maintenance_room_states (
					id, property_id, room_id, status, reason,
					blocked_at, expected_return_at
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`,
			id.String(),
			s.property.id.String(),
			room.id.String(),
			status,
			reason,
			blockedAt,
			expectedReturn,
		); err != nil {
			return fmt.Errorf("seed maintenance state for room %s: %w", number, err)
		}
	}

	orderID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo maintenance order ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO maintenance_work_orders (
				id, property_id, room_id, status, priority, category,
				title, description, blocks_occupancy
			)
			VALUES (
				$1, $2, $3, 'OPEN', 'HIGH', 'HVAC',
				'Demo air-conditioning repair',
				'Mock work order for the development showcase.',
				true
			)
		`,
		orderID.String(),
		s.property.id.String(),
		rooms["302"].id.String(),
	); err != nil {
		return fmt.Errorf("seed demo maintenance work order: %w", err)
	}
	return nil
}

func (s *seeder) seedAvailability(roomTypes map[string]roomTypeSeed) error {
	overrideID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo inventory override ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO room_type_inventory_overrides (
				id, property_id, room_type_id, inventory_date,
				sellable_inventory, reason
			)
			VALUES ($1, $2, $3, $4, 0, 'Demo sold-out date for availability testing.')
		`,
		overrideID.String(),
		s.property.id.String(),
		roomTypes["executive-suite"].id.String(),
		s.today.AddDate(0, 0, 20),
	); err != nil {
		return fmt.Errorf("seed demo inventory override: %w", err)
	}
	restrictionID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo availability restriction ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO room_type_availability_restrictions (
				id, property_id, room_type_id, restriction_date,
				restriction_type, reason
			)
			VALUES ($1, $2, $3, $4, 'CLOSED_TO_ARRIVAL', 'Demo arrival restriction.')
		`,
		restrictionID.String(),
		s.property.id.String(),
		roomTypes["classic-queen"].id.String(),
		s.today.AddDate(0, 0, 14),
	); err != nil {
		return fmt.Errorf("seed demo availability restriction: %w", err)
	}
	return nil
}

func (s *seeder) seedBilling(
	guests map[string]guestSeed,
	reservations map[string]reservationSeed,
	stays map[string]staySeed,
) error {
	currentReservation := reservations["DEMO-CHECKED-IN"]
	currentStay := stays["current"]
	currentGuest := guests["thabo.sample@example.test"]

	partialInvoiceID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo partial invoice ID: %w", err)
	}
	partialLineID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo partial invoice line ID: %w", err)
	}
	totalMinor := currentReservation.accommodation * 100
	paidMinor := totalMinor / 2
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO invoices (
				id, property_id, reservation_id, stay_id, guest_id,
				invoice_number, status, currency, subtotal_minor,
				total_minor, paid_minor, balance_minor, notes, issued_at, due_at
			)
			VALUES (
				$1, $2, $3, $4, $5, 'DEMO-INV-001', 'PARTIALLY_PAID',
				$6, $7, $7, $8, ($7::bigint - $8::bigint), 'Demo partial-payment invoice.',
				$9, $10
			)
		`,
		partialInvoiceID.String(),
		s.property.id.String(),
		currentReservation.id.String(),
		currentStay.id.String(),
		currentGuest.id.String(),
		s.property.currency,
		totalMinor,
		paidMinor,
		s.now.Add(-24*time.Hour),
		s.now.AddDate(0, 0, 7),
	); err != nil {
		return fmt.Errorf("seed demo partially-paid invoice: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO invoice_line_items (
				id, invoice_id, property_id, description,
				quantity, unit_amount_minor, amount_minor,
				discount_minor, tax_minor, total_minor, source_type,
				source_id, service_date
			)
			VALUES (
				$1, $2, $3, 'Accommodation - Demo Classic Queen',
				1, $4, $4, 0, 0, $4, 'reservation',
				$5, $6
			)
		`,
		partialLineID.String(),
		partialInvoiceID.String(),
		s.property.id.String(),
		totalMinor,
		currentReservation.id.String(),
		currentReservation.checkIn,
	); err != nil {
		return fmt.Errorf("seed demo partial invoice line: %w", err)
	}

	paymentID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo payment ID: %w", err)
	}
	processingAt := s.now.Add(-2 * time.Hour)
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO payments (
				id, property_id, guest_id, status, method, currency,
				amount_minor, net_minor, description, created_at, updated_at,
				processing_at, succeeded_at
			)
			VALUES (
				$1, $2, $3, 'SUCCEEDED', 'CASH', $4, $5, $5,
				'Demo front-desk payment.', $6, $7, $8, $7
			)
		`,
		paymentID.String(),
		s.property.id.String(),
		currentGuest.id.String(),
		s.property.currency,
		paidMinor,
		processingAt,
		s.now,
		processingAt,
	); err != nil {
		return fmt.Errorf("seed demo payment: %w", err)
	}
	allocationID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo payment allocation ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO payment_allocations (
				id, property_id, payment_id, invoice_id, amount_minor
			)
			VALUES ($1, $2, $3, $4, $5)
		`,
		allocationID.String(),
		s.property.id.String(),
		paymentID.String(),
		partialInvoiceID.String(),
		paidMinor,
	); err != nil {
		return fmt.Errorf("seed demo payment allocation: %w", err)
	}

	issuedReservation := reservations["DEMO-ARRIVING"]
	issuedGuest := guests["amina.demo@example.test"]
	issuedInvoiceID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo issued invoice ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO invoices (
				id, property_id, reservation_id, guest_id, invoice_number,
				status, currency, subtotal_minor, total_minor, balance_minor,
				notes, issued_at, due_at
			)
			VALUES (
				$1, $2, $3, $4, 'DEMO-INV-002', 'ISSUED', $5,
				$6, $6, $6, 'Demo upcoming-stay invoice.',
				$7, $8
			)
		`,
		issuedInvoiceID.String(),
		s.property.id.String(),
		issuedReservation.id.String(),
		issuedGuest.id.String(),
		s.property.currency,
		issuedReservation.accommodation*100,
		s.now,
		s.now.AddDate(0, 0, 7),
	); err != nil {
		return fmt.Errorf("seed demo issued invoice: %w", err)
	}
	issuedLineID, err := identifiers.New()
	if err != nil {
		return fmt.Errorf("generate demo issued invoice line ID: %w", err)
	}
	if _, err := s.db.Exec(
		s.ctx,
		`
			INSERT INTO invoice_line_items (
				id, invoice_id, property_id, description,
				quantity, unit_amount_minor, amount_minor,
				discount_minor, tax_minor, total_minor, source_type,
				source_id, service_date
			)
			VALUES (
				$1, $2, $3, 'Accommodation - Demo Deluxe King',
				1, $4, $4, 0, 0, $4, 'reservation',
				$5, $6
			)
		`,
		issuedLineID.String(),
		issuedInvoiceID.String(),
		s.property.id.String(),
		issuedReservation.accommodation*100,
		issuedReservation.id.String(),
		issuedReservation.checkIn,
	); err != nil {
		return fmt.Errorf("seed demo issued invoice line: %w", err)
	}

	return nil
}
