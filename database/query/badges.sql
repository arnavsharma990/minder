-- SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
-- SPDX-License-Identifier: Apache-2.0

-- CreateBadge creates a badge for a profile, optionally scoped to an entity.
-- name: CreateBadge :one
INSERT INTO badges (
    project_id,
    profile_id,
    entity_id
) VALUES (
    sqlc.arg(project_id),
    sqlc.arg(profile_id),
    sqlc.narg(entity_id)
)
RETURNING *;

-- GetProfileIDByProjectAndName returns the ID of a profile by name.
-- name: GetProfileIDByProjectAndName :one
SELECT id
FROM profiles
WHERE project_id = sqlc.arg(project_id)
  AND lower(name) = lower(sqlc.arg(name));

-- GetBadgeByID returns a badge with the status needed to render it.
-- name: GetBadgeByID :one
SELECT
    b.id,
    b.project_id,
    b.profile_id,
    b.entity_id,
    b.created_at,
    p.name AS profile_name,
    COALESCE(ei.name, '') AS entity_name,
    ps.profile_status
FROM badges b
INNER JOIN profiles p ON p.id = b.profile_id
INNER JOIN profile_status ps ON ps.profile_id = b.profile_id
LEFT JOIN entity_instances ei ON ei.id = b.entity_id
WHERE b.id = sqlc.arg(id);

-- ListBadgesByProject lists the badges of a project.
-- name: ListBadgesByProject :many
SELECT
    b.id,
    b.project_id,
    b.profile_id,
    b.entity_id,
    b.created_at,
    p.name AS profile_name,
    COALESCE(ei.name, '') AS entity_name
FROM badges b
INNER JOIN profiles p ON p.id = b.profile_id
LEFT JOIN entity_instances ei ON ei.id = b.entity_id
WHERE b.project_id = sqlc.arg(project_id)
ORDER BY b.created_at DESC;

-- DeleteBadge deletes a badge from a project.
-- name: DeleteBadge :execrows
DELETE FROM badges
WHERE id = sqlc.arg(id)
  AND project_id = sqlc.arg(project_id);

-- GetRuleEvaluationStatusCountsByProfileAndEntity aggregates the latest
-- evaluation statuses of a profile for a single entity.
-- name: GetRuleEvaluationStatusCountsByProfileAndEntity :one
SELECT
    COUNT(es.id)::bigint AS total,
    COUNT(es.id) FILTER (WHERE es.status = 'failure')::bigint AS failures,
    COUNT(es.id) FILTER (WHERE es.status = 'error')::bigint AS errors
FROM latest_evaluation_statuses les
INNER JOIN evaluation_rule_entities ere ON ere.id = les.rule_entity_id
INNER JOIN evaluation_statuses es ON es.id = les.evaluation_history_id
WHERE les.profile_id = sqlc.arg(profile_id)
  AND ere.entity_instance_id = sqlc.arg(entity_id);
