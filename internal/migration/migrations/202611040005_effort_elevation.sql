-- +goose Up
ALTER TABLE segment_efforts
 ADD COLUMN ascent_m double precision CHECK (ascent_m >= 0 AND ascent_m < 'Infinity'::double precision),
 ADD COLUMN average_grade_percent double precision
 CHECK (average_grade_percent > '-Infinity'::double precision AND average_grade_percent < 'Infinity'::double precision);

-- +goose Down
ALTER TABLE segment_efforts DROP COLUMN average_grade_percent, DROP COLUMN ascent_m;
