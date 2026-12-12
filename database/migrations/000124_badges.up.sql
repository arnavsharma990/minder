-- SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
-- SPDX-License-Identifier: Apache-2.0

BEGIN;

-- A badge is a public, revocable export of a profile's evaluation status.
-- When entity_id is set, the badge is scoped to a single entity; otherwise it
-- reflects the status of the whole profile.
CREATE TABLE badges (
    id UUID NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    entity_id UUID REFERENCES entity_instances(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- A profile/entity pair can only have one badge. COALESCE is required because
-- NULL values are considered distinct in a unique index.
CREATE UNIQUE INDEX badges_profile_entity_key
    ON badges (profile_id, COALESCE(entity_id, '00000000-0000-0000-0000-000000000000'::UUID));

CREATE INDEX badges_project_idx ON badges (project_id);

COMMIT;
