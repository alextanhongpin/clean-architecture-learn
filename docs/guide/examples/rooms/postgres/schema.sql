CREATE TABLE bookings (
    id     text PRIMARY KEY,
    room   integer NOT NULL,
    nights daterange NOT NULL,
    CONSTRAINT bookings_no_overlap EXCLUDE USING gist (
        int4range(room, room, '[]') WITH &&, -- the same room
        nights WITH &&                       -- and a shared night
    )
);
