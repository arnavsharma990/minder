// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package controlplane

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/mindersec/minder/internal/badge"
	"github.com/mindersec/minder/internal/db"
	"github.com/mindersec/minder/internal/util"
	pb "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
)

const (
	// badgePathPrefix is the public path under which SVG badges are served.
	badgePathPrefix = "/badge/"
	badgeErrMsg     = "error retrieving badges"
	// badgeCacheSeconds is how long public badges may be cached.
	badgeCacheSeconds = 300
)

// ListBadges lists the badges of the current project.
func (s *Server) ListBadges(
	ctx context.Context,
	_ *pb.ListBadgesRequest,
) (*pb.ListBadgesResponse, error) {
	projectID := GetProjectID(ctx)

	rows, err := s.store.ListBadgesByProject(ctx, projectID)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("error listing badges")
		return nil, util.UserVisibleError(codes.Internal, badgeErrMsg)
	}

	badges := make([]*pb.Badge, 0, len(rows))
	for _, row := range rows {
		badges = append(badges, &pb.Badge{
			Id:          row.ID.String(),
			ProfileId:   row.ProfileID.String(),
			ProfileName: row.ProfileName,
			EntityId:    uuidToString(row.EntityID),
			EntityName:  row.EntityName,
			BadgeUrl:    BadgeURL(row.ID),
			CreatedAt:   timestamppb.New(row.CreatedAt),
		})
	}

	return &pb.ListBadgesResponse{Badges: badges}, nil
}

// CreateBadge creates a badge for a profile, optionally scoped to an entity.
func (s *Server) CreateBadge(
	ctx context.Context,
	in *pb.CreateBadgeRequest,
) (*pb.CreateBadgeResponse, error) {
	projectID := GetProjectID(ctx)

	profileID, err := s.store.GetProfileIDByProjectAndName(ctx, db.GetProfileIDByProjectAndNameParams{
		ProjectID: projectID,
		Name:      in.GetProfileName(),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, util.UserVisibleError(codes.NotFound, "profile %q not found", in.GetProfileName())
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("error looking up profile")
		return nil, util.UserVisibleError(codes.Internal, "error creating badge")
	}

	entityID := uuid.NullUUID{}
	if in.GetEntityId() != "" {
		parsed, err := uuid.Parse(in.GetEntityId())
		if err != nil {
			return nil, util.UserVisibleError(codes.InvalidArgument, "invalid entity ID")
		}
		if _, err := s.entityService.GetEntityByID(ctx, parsed, projectID); err != nil {
			return nil, util.UserVisibleError(codes.NotFound, "entity %s not found", parsed)
		}
		entityID = uuid.NullUUID{UUID: parsed, Valid: true}
	}

	created, err := s.store.CreateBadge(ctx, db.CreateBadgeParams{
		ProjectID: projectID,
		ProfileID: profileID,
		EntityID:  entityID,
	})
	if err != nil {
		if db.ErrIsUniqueViolation(err) {
			return nil, util.UserVisibleError(codes.AlreadyExists,
				"a badge for this profile and entity already exists")
		}
		zerolog.Ctx(ctx).Error().Err(err).Msg("error creating badge")
		return nil, util.UserVisibleError(codes.Internal, "error creating badge")
	}

	row, err := s.store.GetBadgeByID(ctx, created.ID)
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("error reading created badge")
		return nil, util.UserVisibleError(codes.Internal, "error creating badge")
	}

	return &pb.CreateBadgeResponse{Badge: badgeFromGetRow(row)}, nil
}

// DeleteBadge deletes a badge from the current project.
func (s *Server) DeleteBadge(
	ctx context.Context,
	in *pb.DeleteBadgeRequest,
) (*pb.DeleteBadgeResponse, error) {
	badgeID, err := uuid.Parse(in.GetId())
	if err != nil {
		return nil, util.UserVisibleError(codes.InvalidArgument, "invalid badge ID")
	}

	deleted, err := s.store.DeleteBadge(ctx, db.DeleteBadgeParams{
		ID:        badgeID,
		ProjectID: GetProjectID(ctx),
	})
	if err != nil {
		zerolog.Ctx(ctx).Error().Err(err).Msg("error deleting badge")
		return nil, util.UserVisibleError(codes.Internal, "error deleting badge")
	}
	if deleted == 0 {
		return nil, util.UserVisibleError(codes.NotFound, "badge %s not found", badgeID)
	}

	return &pb.DeleteBadgeResponse{}, nil
}

// HandleBadge serves the public SVG badge for a badge ID. It is registered
// outside the authenticated API, as badges are meant to be embedded in public
// READMEs.
func (s *Server) HandleBadge() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := badgeIDFromPath(r.URL.Path)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		row, err := s.store.GetBadgeByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			zerolog.Ctx(r.Context()).Error().Err(err).Msg("error reading badge")
			http.Error(w, "error reading badge", http.StatusInternalServerError)
			return
		}

		status := badge.FromProfileStatus(string(row.ProfileStatus))
		if row.EntityID.Valid {
			counts, err := s.store.GetRuleEvaluationStatusCountsByProfileAndEntity(
				r.Context(),
				db.GetRuleEvaluationStatusCountsByProfileAndEntityParams{
					ProfileID: row.ProfileID,
					EntityID:  row.EntityID.UUID,
				},
			)
			if err != nil {
				zerolog.Ctx(r.Context()).Error().Err(err).Msg("error reading badge status")
				http.Error(w, "error reading badge status", http.StatusInternalServerError)
				return
			}
			status = badge.FromCounts(counts.Total, counts.Failures, counts.Errors)
		}

		title := fmt.Sprintf("Minder: %s", row.ProfileName)
		if row.EntityName != "" {
			title = fmt.Sprintf("Minder: %s on %s", row.ProfileName, row.EntityName)
		}

		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", badgeCacheSeconds))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err := w.Write([]byte(badge.Render(row.ProfileName, status, title))); err != nil {
			zerolog.Ctx(r.Context()).Error().Err(err).Msg("error writing badge")
		}
	}
}

// BadgeURL returns the public path of the SVG badge with the given ID.
func BadgeURL(id uuid.UUID) string {
	return fmt.Sprintf("%s%s.svg", badgePathPrefix, id)
}

// badgeIDFromPath extracts the badge ID from a public badge path.
func badgeIDFromPath(path string) (uuid.UUID, error) {
	raw := strings.TrimPrefix(path, badgePathPrefix)
	raw = strings.TrimSuffix(raw, ".svg")
	if strings.Contains(raw, "/") {
		return uuid.Nil, fmt.Errorf("invalid badge path")
	}
	return uuid.Parse(raw)
}

// badgeFromGetRow converts a badge lookup row into its protobuf representation.
func badgeFromGetRow(row db.GetBadgeByIDRow) *pb.Badge {
	return &pb.Badge{
		Id:          row.ID.String(),
		ProfileId:   row.ProfileID.String(),
		ProfileName: row.ProfileName,
		EntityId:    uuidToString(row.EntityID),
		EntityName:  row.EntityName,
		BadgeUrl:    BadgeURL(row.ID),
		CreatedAt:   timestamppb.New(row.CreatedAt),
	}
}

// uuidToString converts an optional UUID to a string, returning "" when unset.
func uuidToString(id uuid.NullUUID) string {
	if !id.Valid {
		return ""
	}
	return id.UUID.String()
}
