BEGIN;
CREATE TABLE project (
    id bigint PRIMARY KEY,
    guests_allowed boolean NOT NULL,
    approval_required boolean NOT NULL,
    duration_minutes integer NOT NULL CHECK(duration_minutes BETWEEN 1 AND 525600),
    horizon_days integer NOT NULL CHECK(horizon_days BETWEEN 1 AND 3650),
    active_limit integer NOT NULL CHECK(active_limit > 0)
);
CREATE TABLE project_member (
    project_id bigint NOT NULL REFERENCES project,
    id bigint NOT NULL,
    session_hash bytea NOT NULL UNIQUE,
    can_book boolean NOT NULL,
    PRIMARY KEY(project_id,id)
);
CREATE TABLE resource (
    project_id bigint NOT NULL REFERENCES project,
    id bigint NOT NULL,
    name text NOT NULL,
    room_id bigint,
    available boolean NOT NULL,
    bookable boolean NOT NULL,
    published boolean NOT NULL,
    PRIMARY KEY(project_id,id),
    FOREIGN KEY(project_id,room_id) REFERENCES resource,
    CHECK (room_id IS NULL OR room_id <> id)
);
CREATE TABLE booking (
    project_id bigint NOT NULL REFERENCES project,
    id bigint GENERATED ALWAYS AS IDENTITY,
    member_id bigint,
    guest_email text,
    guest_hash bytea UNIQUE,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL CHECK(ends_at>starts_at),
    purpose text NOT NULL,
    status text NOT NULL CHECK(status IN ('pending','confirmed','cancelled','expired','rejected')),
    PRIMARY KEY(project_id,id),
    FOREIGN KEY(project_id,member_id) REFERENCES project_member,
    CHECK(num_nonnulls(member_id,guest_email)=1 AND (guest_email IS NULL)=(guest_hash IS NULL))
);
CREATE TABLE booking_item (
    project_id bigint NOT NULL,
    booking_id bigint NOT NULL,
    resource_id bigint NOT NULL,
    PRIMARY KEY(project_id,booking_id,resource_id),
    FOREIGN KEY(project_id,booking_id) REFERENCES booking,
    FOREIGN KEY(project_id,resource_id) REFERENCES resource
);
CREATE TABLE booking_event (
    project_id bigint NOT NULL,
    booking_id bigint NOT NULL,
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    new_status text NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    FOREIGN KEY(project_id,booking_id) REFERENCES booking
);
CREATE TABLE guest_outbox (
    project_id bigint NOT NULL,
    booking_id bigint NOT NULL,
    link_token text NOT NULL UNIQUE,
    PRIMARY KEY(project_id,booking_id),
    FOREIGN KEY(project_id,booking_id) REFERENCES booking
);
CREATE VIEW active_occupancy AS
SELECT i.project_id,i.booking_id,i.resource_id,b.starts_at,b.ends_at
FROM booking_item i JOIN booking b ON (b.project_id,b.id)=(i.project_id,i.booking_id)
WHERE b.status IN ('confirmed','pending');
COMMIT;
