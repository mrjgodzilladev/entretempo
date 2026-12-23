-- AH-GOV-004: shared resources (rooms, equipment) competing with bookings.

CREATE TABLE resource (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  name text NOT NULL,
  kind text NOT NULL DEFAULT 'room' CHECK (kind IN ('room', 'equipment', 'other')),
  active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (organization_id, name)
);
CREATE INDEX resource_org_idx ON resource(organization_id);
ALTER TABLE resource ADD CONSTRAINT resource_id_org_uq UNIQUE (id, organization_id);

-- A service may require several resources. Composite FKs make the tenant part
-- of every reference, so a service can never require another org's resource.
CREATE TABLE service_resource (
  organization_id bigint NOT NULL REFERENCES organization(id),
  service_id bigint NOT NULL,
  resource_id bigint NOT NULL,
  PRIMARY KEY (service_id, resource_id),
  FOREIGN KEY (service_id, organization_id) REFERENCES service(id, organization_id) ON DELETE CASCADE,
  FOREIGN KEY (resource_id, organization_id) REFERENCES resource(id, organization_id) ON DELETE CASCADE
);
CREATE INDEX service_resource_resource_idx ON service_resource(resource_id);

-- The resource side of the occupancy ledger. One resource is one bookable
-- unit; two identical rooms are two rows.
CREATE TABLE resource_occupancy (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  organization_id bigint NOT NULL REFERENCES organization(id),
  resource_id bigint NOT NULL,
  during tstzrange NOT NULL,
  booking_id bigint,
  block_id bigint,
  released_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK (NOT isempty(during)),
  CHECK ((booking_id IS NOT NULL) <> (block_id IS NOT NULL)),
  FOREIGN KEY (resource_id, organization_id) REFERENCES resource(id, organization_id),
  FOREIGN KEY (booking_id, organization_id) REFERENCES booking(id, organization_id),
  FOREIGN KEY (block_id, organization_id) REFERENCES block(id, organization_id),
  CONSTRAINT resource_occupancy_no_overlap EXCLUDE USING gist (
    organization_id WITH =,
    resource_id WITH =,
    during WITH &&
  ) WHERE (released_at IS NULL)
);
CREATE INDEX resource_occupancy_lookup ON resource_occupancy USING gist (organization_id, resource_id, during)
  WHERE released_at IS NULL;
CREATE UNIQUE INDEX resource_occupancy_active_booking_uq
  ON resource_occupancy(booking_id, resource_id)
  WHERE booking_id IS NOT NULL AND released_at IS NULL;
CREATE INDEX resource_occupancy_booking_idx ON resource_occupancy(booking_id);

ALTER TABLE resource ENABLE ROW LEVEL SECURITY;
ALTER TABLE service_resource ENABLE ROW LEVEL SECURITY;
ALTER TABLE resource_occupancy ENABLE ROW LEVEL SECURITY;

CREATE POLICY org_isolation ON resource USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON service_resource USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
CREATE POLICY org_isolation ON resource_occupancy USING (organization_id = app.current_organization_id())
  WITH CHECK (organization_id = app.current_organization_id());
