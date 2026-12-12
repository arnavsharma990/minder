// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package controlplane

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	mockdb "github.com/mindersec/minder/database/mock"
	"github.com/mindersec/minder/internal/db"
	"github.com/mindersec/minder/internal/engine/engcontext"
	mockentitysvc "github.com/mindersec/minder/internal/entities/service/mock"
	pb "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
)

func badgeTestContext(projectID uuid.UUID) context.Context {
	return engcontext.WithEntityContext(context.Background(), &engcontext.EntityContext{
		Project: engcontext.Project{ID: projectID},
	})
}

func TestListBadges(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	profileID := uuid.New()
	badgeID := uuid.New()
	entityID := uuid.New()
	createdAt := time.Now()

	tests := []struct {
		name      string
		setup     func(*mockdb.MockStore)
		wantCount int
		wantErr   bool
	}{
		{
			name: "success",
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					ListBadgesByProject(gomock.Any(), projectID).
					Return([]db.ListBadgesByProjectRow{
						{
							ID:          badgeID,
							ProjectID:   projectID,
							ProfileID:   profileID,
							EntityID:    uuid.NullUUID{UUID: entityID, Valid: true},
							CreatedAt:   createdAt,
							ProfileName: "security-baseline",
							EntityName:  "acme/api",
						},
						{
							ID:          uuid.New(),
							ProjectID:   projectID,
							ProfileID:   profileID,
							CreatedAt:   createdAt,
							ProfileName: "security-baseline",
						},
					}, nil)
			},
			wantCount: 2,
		},
		{
			name: "empty list",
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					ListBadgesByProject(gomock.Any(), projectID).
					Return([]db.ListBadgesByProjectRow{}, nil)
			},
			wantCount: 0,
		},
		{
			name: "store error",
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					ListBadgesByProject(gomock.Any(), projectID).
					Return(nil, errors.New("db failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			tt.setup(store)

			server := &Server{store: store}
			resp, err := server.ListBadges(badgeTestContext(projectID), &pb.ListBadgesRequest{})

			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, resp)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Len(t, resp.GetBadges(), tt.wantCount)

			if tt.wantCount == 2 {
				got := resp.GetBadges()[0]
				assert.Equal(t, badgeID.String(), got.GetId())
				assert.Equal(t, profileID.String(), got.GetProfileId())
				assert.Equal(t, "security-baseline", got.GetProfileName())
				assert.Equal(t, entityID.String(), got.GetEntityId())
				assert.Equal(t, "acme/api", got.GetEntityName())
				assert.Equal(t, BadgeURL(badgeID), got.GetBadgeUrl())
				assert.Equal(t, "", resp.GetBadges()[1].GetEntityId())
			}
		})
	}
}

func TestCreateBadge(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	profileID := uuid.New()
	badgeID := uuid.New()
	entityID := uuid.New()
	createdAt := time.Now()

	tests := []struct {
		name     string
		entityID string
		setup    func(*mockdb.MockStore, *mockentitysvc.MockEntityService)
		wantErr  string
	}{
		{
			name: "profile-scoped badge",
			setup: func(store *mockdb.MockStore, _ *mockentitysvc.MockEntityService) {
				store.EXPECT().
					GetProfileIDByProjectAndName(gomock.Any(), db.GetProfileIDByProjectAndNameParams{
						ProjectID: projectID,
						Name:      "security-baseline",
					}).
					Return(profileID, nil)
				store.EXPECT().
					CreateBadge(gomock.Any(), db.CreateBadgeParams{
						ProjectID: projectID,
						ProfileID: profileID,
					}).
					Return(db.Badge{ID: badgeID, ProjectID: projectID, ProfileID: profileID, CreatedAt: createdAt}, nil)
				store.EXPECT().
					GetBadgeByID(gomock.Any(), badgeID).
					Return(db.GetBadgeByIDRow{
						ID:            badgeID,
						ProjectID:     projectID,
						ProfileID:     profileID,
						CreatedAt:     createdAt,
						ProfileName:   "security-baseline",
						ProfileStatus: db.EvalStatusTypesSuccess,
					}, nil)
			},
		},
		{
			name:     "entity-scoped badge",
			entityID: entityID.String(),
			setup: func(store *mockdb.MockStore, entitySvc *mockentitysvc.MockEntityService) {
				store.EXPECT().
					GetProfileIDByProjectAndName(gomock.Any(), gomock.Any()).
					Return(profileID, nil)
				entitySvc.EXPECT().
					GetEntityByID(gomock.Any(), entityID, projectID).
					Return(&pb.EntityInstance{Id: entityID.String(), Name: "acme/api"}, nil)
				store.EXPECT().
					CreateBadge(gomock.Any(), db.CreateBadgeParams{
						ProjectID: projectID,
						ProfileID: profileID,
						EntityID:  uuid.NullUUID{UUID: entityID, Valid: true},
					}).
					Return(db.Badge{ID: badgeID, ProjectID: projectID, ProfileID: profileID, CreatedAt: createdAt}, nil)
				store.EXPECT().
					GetBadgeByID(gomock.Any(), badgeID).
					Return(db.GetBadgeByIDRow{
						ID:            badgeID,
						ProjectID:     projectID,
						ProfileID:     profileID,
						EntityID:      uuid.NullUUID{UUID: entityID, Valid: true},
						CreatedAt:     createdAt,
						ProfileName:   "security-baseline",
						EntityName:    "acme/api",
						ProfileStatus: db.EvalStatusTypesFailure,
					}, nil)
			},
		},
		{
			name: "profile not found",
			setup: func(store *mockdb.MockStore, _ *mockentitysvc.MockEntityService) {
				store.EXPECT().
					GetProfileIDByProjectAndName(gomock.Any(), gomock.Any()).
					Return(uuid.Nil, sql.ErrNoRows)
			},
			wantErr: "not found",
		},
		{
			name:     "entity not found",
			entityID: entityID.String(),
			setup: func(store *mockdb.MockStore, entitySvc *mockentitysvc.MockEntityService) {
				store.EXPECT().
					GetProfileIDByProjectAndName(gomock.Any(), gomock.Any()).
					Return(profileID, nil)
				entitySvc.EXPECT().
					GetEntityByID(gomock.Any(), entityID, projectID).
					Return(nil, errors.New("no such entity"))
			},
			wantErr: "not found",
		},
		{
			name: "duplicate badge",
			setup: func(store *mockdb.MockStore, _ *mockentitysvc.MockEntityService) {
				store.EXPECT().
					GetProfileIDByProjectAndName(gomock.Any(), gomock.Any()).
					Return(profileID, nil)
				store.EXPECT().
					CreateBadge(gomock.Any(), gomock.Any()).
					Return(db.Badge{}, &pq.Error{Code: "23505"})
			},
			wantErr: "already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			entitySvc := mockentitysvc.NewMockEntityService(ctrl)
			tt.setup(store, entitySvc)

			server := &Server{store: store, entityService: entitySvc}
			req := &pb.CreateBadgeRequest{ProfileName: "security-baseline"}
			if tt.entityID != "" {
				req.EntityId = &tt.entityID
			}

			resp, err := server.CreateBadge(badgeTestContext(projectID), req)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				require.Nil(t, resp)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, badgeID.String(), resp.GetBadge().GetId())
			assert.Equal(t, BadgeURL(badgeID), resp.GetBadge().GetBadgeUrl())
		})
	}
}

func TestDeleteBadge(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	badgeID := uuid.New()

	tests := []struct {
		name    string
		id      string
		setup   func(*mockdb.MockStore)
		wantErr string
	}{
		{
			name: "success",
			id:   badgeID.String(),
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteBadge(gomock.Any(), db.DeleteBadgeParams{ID: badgeID, ProjectID: projectID}).
					Return(int64(1), nil)
			},
		},
		{
			name: "not found",
			id:   badgeID.String(),
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteBadge(gomock.Any(), gomock.Any()).
					Return(int64(0), nil)
			},
			wantErr: "not found",
		},
		{
			name:    "invalid id",
			id:      "not-a-uuid",
			setup:   func(*mockdb.MockStore) {},
			wantErr: "invalid badge ID",
		},
		{
			name: "store error",
			id:   badgeID.String(),
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					DeleteBadge(gomock.Any(), gomock.Any()).
					Return(int64(0), errors.New("db failed"))
			},
			wantErr: "error deleting badge",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			tt.setup(store)

			server := &Server{store: store}
			resp, err := server.DeleteBadge(badgeTestContext(projectID), &pb.DeleteBadgeRequest{Id: tt.id})

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, resp)
		})
	}
}

func TestHandleBadge(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	profileID := uuid.New()
	badgeID := uuid.New()
	entityID := uuid.New()

	tests := []struct {
		name       string
		path       string
		setup      func(*mockdb.MockStore)
		wantStatus int
		wantBody   string
	}{
		{
			name: "profile status",
			path: badgePathPrefix + badgeID.String() + ".svg",
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetBadgeByID(gomock.Any(), badgeID).
					Return(db.GetBadgeByIDRow{
						ID:            badgeID,
						ProjectID:     projectID,
						ProfileID:     profileID,
						ProfileName:   "security-baseline",
						ProfileStatus: db.EvalStatusTypesSuccess,
					}, nil)
			},
			wantStatus: http.StatusOK,
			wantBody:   ">passing<",
		},
		{
			name: "entity scoped status",
			path: badgePathPrefix + badgeID.String() + ".svg",
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetBadgeByID(gomock.Any(), badgeID).
					Return(db.GetBadgeByIDRow{
						ID:            badgeID,
						ProjectID:     projectID,
						ProfileID:     profileID,
						EntityID:      uuid.NullUUID{UUID: entityID, Valid: true},
						ProfileName:   "security-baseline",
						EntityName:    "acme/api",
						ProfileStatus: db.EvalStatusTypesSuccess,
					}, nil)
				store.EXPECT().
					GetRuleEvaluationStatusCountsByProfileAndEntity(
						gomock.Any(),
						db.GetRuleEvaluationStatusCountsByProfileAndEntityParams{
							ProfileID: profileID,
							EntityID:  entityID,
						}).
					Return(db.GetRuleEvaluationStatusCountsByProfileAndEntityRow{
						Total:    10,
						Failures: 2,
					}, nil)
			},
			wantStatus: http.StatusOK,
			wantBody:   ">failing<",
		},
		{
			name: "not found",
			path: badgePathPrefix + badgeID.String() + ".svg",
			setup: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetBadgeByID(gomock.Any(), badgeID).
					Return(db.GetBadgeByIDRow{}, sql.ErrNoRows)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid id",
			path:       badgePathPrefix + "not-a-uuid.svg",
			setup:      func(*mockdb.MockStore) {},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			tt.setup(store)

			server := &Server{store: store}
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			server.HandleBadge()(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantBody != "" {
				assert.Contains(t, rec.Body.String(), tt.wantBody)
				assert.Equal(t, "image/svg+xml", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestBadgeIDFromPath(t *testing.T) {
	t.Parallel()

	id := uuid.New()

	tests := []struct {
		path    string
		want    uuid.UUID
		wantErr bool
	}{
		{badgePathPrefix + id.String() + ".svg", id, false},
		{badgePathPrefix + id.String(), id, false},
		{badgePathPrefix + "nope.svg", uuid.Nil, true},
		{badgePathPrefix + id.String() + "/extra.svg", uuid.Nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			got, err := badgeIDFromPath(tt.path)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
