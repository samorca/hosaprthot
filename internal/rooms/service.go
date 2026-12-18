package rooms

import (
	"context"
	"errors"
	"time"

	"github.com/samorca/gcirh/internal/platform/database"
	"github.com/samorca/gcirh/internal/platform/identifiers"
	"github.com/samorca/gcirh/internal/platform/pagination"
)

type Clock func() time.Time
type IDGenerator func() (identifiers.ID, error)

type ServiceConfig struct {
	Repository  Repository
	Database    database.Querier
	Clock       Clock
	IDGenerator IDGenerator
}

type Service struct {
	repository Repository
	db         database.Querier
	clock      Clock
	generateID IDGenerator
}

func NewService(cfg ServiceConfig) (*Service, error) {
	if cfg.Repository == nil {
		return nil, errors.New("rooms repository must not be nil")
	}
	if cfg.Database == nil {
		return nil, errors.New("rooms database must not be nil")
	}
	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}
	generateID := cfg.IDGenerator
	if generateID == nil {
		generateID = identifiers.New
	}
	return &Service{repository: cfg.Repository, db: cfg.Database, clock: clock, generateID: generateID}, nil
}

func (s *Service) GetPublicRoomTypeByCode(ctx context.Context, propertyID identifiers.ID, code string) (*RoomType, error) {
	return s.repository.GetRoomTypeByCode(ctx, s.db, propertyID, code)
}

func (s *Service) CreateRoomType(ctx context.Context, propertyID identifiers.ID, input CreateRoomTypeInput) (*RoomType, error) {
	id, err := s.generateID()
	if err != nil {
		return nil, err
	}
	now := s.clock()
	roomType := &RoomType{ID: id, PropertyID: propertyID, Name: input.Name, Code: input.Code, Description: input.Description, Status: input.Status, Occupancy: input.Occupancy, Bed: input.Bed, Size: input.Size, PublicVisible: input.PublicVisible, SortOrder: input.SortOrder, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateRoomType(ctx, s.db, roomType); err != nil {
		return nil, err
	}
	return roomType, nil
}

func (s *Service) GetRoomType(ctx context.Context, propertyID identifiers.ID, id identifiers.ID) (*RoomType, error) {
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ListRoomTypes(ctx context.Context, filter RoomTypeListFilter, page pagination.Params) ([]RoomType, pagination.Meta, error) {
	items, total, err := s.repository.ListRoomTypes(ctx, s.db, filter, page)
	return items, pagination.NewMeta(page, total), err
}

func (s *Service) UpdateRoomType(ctx context.Context, propertyID, id identifiers.ID, input UpdateRoomType) (*RoomType, error) {
	now := s.clock()
	if err := s.repository.UpdateRoomType(ctx, s.db, propertyID, id, input, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ActivateRoomType(ctx context.Context, propertyID, id identifiers.ID) (*RoomType, error) {
	now := s.clock()
	if err := s.repository.UpdateRoomTypeStatus(ctx, s.db, propertyID, id, StatusActive, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) SetRoomTypeInactive(ctx context.Context, propertyID, id identifiers.ID) (*RoomType, error) {
	now := s.clock()
	if err := s.repository.UpdateRoomTypeStatus(ctx, s.db, propertyID, id, StatusInactive, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) PublishRoomType(ctx context.Context, propertyID, id identifiers.ID) (*RoomType, error) {
	now := s.clock()
	if err := s.repository.SetRoomTypePublicVisibility(ctx, s.db, propertyID, id, true, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) UnpublishRoomType(ctx context.Context, propertyID, id identifiers.ID) (*RoomType, error) {
	now := s.clock()
	if err := s.repository.SetRoomTypePublicVisibility(ctx, s.db, propertyID, id, false, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) DeactivateRoomType(ctx context.Context, propertyID, id identifiers.ID) (*RoomType, error) {
	if err := s.repository.DeactivateRoomType(ctx, s.db, propertyID, id, s.clock()); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ReactivateRoomType(ctx context.Context, propertyID, id identifiers.ID) (*RoomType, error) {
	now := s.clock()
	if err := s.repository.ReactivateRoomType(ctx, s.db, propertyID, id, StatusActive, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomTypeByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) SoftDeleteRoomType(ctx context.Context, propertyID, id identifiers.ID) error {
	return s.repository.SoftDeleteRoomType(ctx, s.db, propertyID, id, s.clock())
}

func (s *Service) CreateAmenity(ctx context.Context, propertyID identifiers.ID, input NewAmenity) (*Amenity, error) {
	id, err := s.generateID()
	if err != nil {
		return nil, err
	}
	now := s.clock()
	amenity := &Amenity{ID: id, PropertyID: propertyID, Name: input.Name, Code: input.Code, Description: input.Description, PublicVisible: input.PublicVisible, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateAmenity(ctx, s.db, amenity); err != nil {
		return nil, err
	}
	return amenity, nil
}

func (s *Service) ListAmenities(ctx context.Context, propertyID identifiers.ID, publicOnly bool) ([]Amenity, error) {
	return s.repository.ListAmenities(ctx, s.db, AmenityListFilter{PropertyID: propertyID, PublicOnly: publicOnly})
}

func (s *Service) UpdateAmenity(ctx context.Context, propertyID, id identifiers.ID, input UpdateAmenity) (*Amenity, error) {
	now := s.clock()
	if err := s.repository.UpdateAmenity(ctx, s.db, propertyID, id, input, now); err != nil {
		return nil, err
	}
	return s.repository.GetAmenityByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) DeleteAmenity(ctx context.Context, propertyID, id identifiers.ID) error {
	return s.repository.DeleteAmenity(ctx, s.db, propertyID, id)
}

func (s *Service) AssignAmenity(ctx context.Context, propertyID, roomTypeID, amenityID identifiers.ID) error {
	now := s.clock()
	return s.repository.AssignAmenity(ctx, s.db, RoomTypeAmenity{PropertyID: propertyID, RoomTypeID: roomTypeID, AmenityID: amenityID, CreatedAt: now})
}

func (s *Service) UnassignAmenity(ctx context.Context, propertyID, roomTypeID, amenityID identifiers.ID) error {
	return s.repository.UnassignAmenity(ctx, s.db, propertyID, roomTypeID, amenityID)
}

func (s *Service) ListRoomTypeAmenities(ctx context.Context, propertyID, roomTypeID identifiers.ID, publicOnly bool) ([]Amenity, error) {
	return s.repository.ListRoomTypeAmenities(ctx, s.db, propertyID, roomTypeID, publicOnly)
}

func (s *Service) CreateRoom(ctx context.Context, propertyID identifiers.ID, input CreateRoomInput) (*Room, error) {
	id, err := s.generateID()
	if err != nil {
		return nil, err
	}
	now := s.clock()
	room := &Room{ID: id, PropertyID: propertyID, RoomTypeID: input.RoomTypeID, Number: input.Number, Name: input.Name, Floor: input.Floor, Building: input.Building, Status: input.Status, OperationalStatus: input.OperationalStatus, Notes: input.Notes, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateRoom(ctx, s.db, room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *Service) GetRoom(ctx context.Context, propertyID, id identifiers.ID) (*Room, error) {
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ListRooms(ctx context.Context, filter RoomListFilter, page pagination.Params) ([]Room, pagination.Meta, error) {
	items, total, err := s.repository.ListRooms(ctx, s.db, filter, page)
	return items, pagination.NewMeta(page, total), err
}

func (s *Service) UpdateRoom(ctx context.Context, propertyID, id identifiers.ID, input UpdateRoom) (*Room, error) {
	now := s.clock()
	if err := s.repository.UpdateRoom(ctx, s.db, propertyID, id, input, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ActivateRoom(ctx context.Context, propertyID, id identifiers.ID) (*Room, error) {
	now := s.clock()
	if err := s.repository.UpdateRoomStatus(ctx, s.db, propertyID, id, StatusActive, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) SetRoomInactive(ctx context.Context, propertyID, id identifiers.ID) (*Room, error) {
	now := s.clock()
	if err := s.repository.UpdateRoomStatus(ctx, s.db, propertyID, id, StatusInactive, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ChangeOperationalStatus(ctx context.Context, propertyID, id identifiers.ID, status OperationalStatus) (*Room, error) {
	now := s.clock()
	if err := s.repository.UpdateOperationalStatus(ctx, s.db, propertyID, id, status, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) DeactivateRoom(ctx context.Context, propertyID, id identifiers.ID) (*Room, error) {
	if err := s.repository.DeactivateRoom(ctx, s.db, propertyID, id, s.clock()); err != nil {
		return nil, err
	}
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) ReactivateRoom(ctx context.Context, propertyID, id identifiers.ID) (*Room, error) {
	now := s.clock()
	if err := s.repository.ReactivateRoom(ctx, s.db, propertyID, id, StatusActive, now); err != nil {
		return nil, err
	}
	return s.repository.GetRoomByPropertyAndID(ctx, s.db, propertyID, id)
}

func (s *Service) SoftDeleteRoom(ctx context.Context, propertyID, id identifiers.ID) error {
	return s.repository.SoftDeleteRoom(ctx, s.db, propertyID, id, s.clock())
}
