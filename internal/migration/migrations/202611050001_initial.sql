-- Fresh-install schema. Pre-release databases are reset, not upgraded.
-- EPSG:4326 is GPS longitude/latitude in degrees; EPSG:3857 is Web Mercator in meters.
-- Heatmap geometry uses EPSG:3857 to match ST_TileEnvelope and web map tiles.
-- +goose Up
-- +goose StatementBegin
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'postgis') THEN
  CREATE EXTENSION postgis WITH SCHEMA public;
 END IF;
END $$;
-- +goose StatementEnd

CREATE TABLE activities (
    id uuid NOT NULL,
    user_pid uuid NOT NULL,
    sha256 character varying(64) NOT NULL,
    recording_id uuid NOT NULL,
    sport text NOT NULL,
    recording_sha256 character varying(64) NOT NULL,
    started_at timestamp with time zone,
    edited_title text,
    edited_location_name text,
    resolved_location_name text,
    resolved_location_source text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    edited_sport text,
    activity_type text DEFAULT 'training'::text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    private_notes text DEFAULT ''::text NOT NULL,
    gear_name text DEFAULT ''::text NOT NULL,
    deleted_at timestamp with time zone,
    matching_error text,
    views_error text,
    fitness_error text,
    source text DEFAULT 'file'::text NOT NULL,
    source_id text DEFAULT ''::text NOT NULL,
    climbs_error text,
    heart_rate_zones_error text,
    CONSTRAINT activities_activity_type_check CHECK ((activity_type = ANY (ARRAY['training'::text, 'race'::text]))),
    CONSTRAINT activities_edited_location_name_check CHECK ((edited_location_name <> ''::text)),
    CONSTRAINT activities_edited_title_check CHECK ((edited_title <> ''::text)),
    CONSTRAINT activities_recording_sha256_check CHECK (((recording_sha256)::text ~ '^[a-f0-9]{64}$'::text)),
    CONSTRAINT activities_resolved_location_name_check CHECK ((resolved_location_name <> ''::text)),
    CONSTRAINT activities_resolved_location_source_check CHECK ((resolved_location_source <> ''::text)),
    CONSTRAINT activities_sha256_check CHECK (((sha256)::text ~ '^[a-f0-9]{64}$'::text)),
    CONSTRAINT activities_sport_check CHECK ((sport <> ''::text))
);

CREATE TABLE activity_achievement_highlights (
    activity_id uuid NOT NULL,
    "position" smallint NOT NULL,
    effort_id uuid NOT NULL,
    segment_id uuid NOT NULL,
    personal_rank smallint NOT NULL CHECK (personal_rank BETWEEN 1 AND 3),
    CONSTRAINT activity_achievement_highlights_position_check CHECK ((("position" >= 0) AND ("position" < 10)))
);

CREATE TABLE activity_achievements (
    activity_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    recording_sha256 text NOT NULL,
    user_pid uuid NOT NULL,
    result_count integer NOT NULL,
    calculated_at timestamp with time zone NOT NULL,
    CONSTRAINT activity_achievements_result_count_check CHECK ((result_count >= 0)),
    CONSTRAINT activity_achievements_recording_sha256_check CHECK ((length(recording_sha256) = 64))
);

CREATE TABLE activity_chart_points (
    recording_id uuid NOT NULL,
    point_no integer NOT NULL,
    sample_no integer NOT NULL,
    elapsed_seconds double precision NOT NULL,
    distance_m double precision,
    elevation_m double precision,
    speed_mps double precision,
    heart_rate_bpm double precision,
    cadence_rpm double precision,
    power_w double precision,
    break_before boolean NOT NULL,
    progress_part integer NOT NULL,
    estimated boolean NOT NULL,
    CONSTRAINT activity_chart_points_elapsed_seconds_check CHECK ((elapsed_seconds >= (0)::double precision)),
    CONSTRAINT activity_chart_points_point_no_check CHECK ((point_no >= 0)),
    CONSTRAINT activity_chart_points_sample_no_check CHECK ((sample_no >= 0))
);

CREATE TABLE activity_loads (
    activity_id uuid NOT NULL,
    user_pid uuid NOT NULL,
    recording_id uuid NOT NULL,
    recording_sha256 text NOT NULL,
    day date NOT NULL,
    training_load double precision NOT NULL,
    method text NOT NULL,
    CONSTRAINT activity_loads_method_check CHECK ((method = ANY (ARRAY['duration-assumption'::text, 'heart-rate-default-maximum'::text, 'heart-rate-ratio'::text, 'heart-rate-zones'::text]))),
    CONSTRAINT activity_loads_training_load_check CHECK ((training_load >= (0)::double precision))
);

CREATE TABLE activity_map_images (
    activity_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    theme text NOT NULL,
    png bytea NOT NULL,
    CONSTRAINT activity_map_images_png_check CHECK (((octet_length(png) >= 8) AND (octet_length(png) <= 2000000))),
    CONSTRAINT activity_map_images_theme_check CHECK ((theme = ANY (ARRAY['light'::text, 'dark'::text])))
);

CREATE TABLE activity_samples (
    recording_id uuid NOT NULL,
    sample_no integer NOT NULL,
    recorded_at timestamp with time zone,
    recorded_at_ns integer NOT NULL,
    "position" geometry(Point,4326),
    elevation_m double precision,
    distance_m double precision,
    heart_rate_bpm double precision,
    cadence_rpm double precision,
    power_w double precision,
    speed_mps double precision,
    temperature_c double precision,
    break_before boolean NOT NULL,
    part_no integer NOT NULL,
    gps_accepted boolean DEFAULT true NOT NULL,
    metrics_continuous boolean DEFAULT true NOT NULL,
    continuity_reason text DEFAULT 'legacy'::text NOT NULL,
    gps_previous_sample integer,
    elevation_previous_sample integer,
    distance_previous_sample integer,
    distance_delta_m double precision,
    distance_delta_source text DEFAULT ''::text NOT NULL,
    progress_m double precision,
    progress_part_no integer DEFAULT 0 NOT NULL,
    progress_estimated boolean DEFAULT false NOT NULL,
    progress_status text DEFAULT 'legacy'::text NOT NULL,
    CONSTRAINT activity_samples_cadence_rpm_check CHECK ((cadence_rpm >= (0)::double precision)),
    CONSTRAINT activity_samples_check CHECK (((gps_previous_sample >= 0) AND (gps_previous_sample < sample_no))),
    CONSTRAINT activity_samples_check1 CHECK (((elevation_previous_sample >= 0) AND (elevation_previous_sample < sample_no))),
    CONSTRAINT activity_samples_check2 CHECK (((distance_previous_sample >= 0) AND (distance_previous_sample < sample_no))),
    CONSTRAINT activity_samples_check3 CHECK (((distance_delta_m IS NULL) OR (distance_previous_sample IS NOT NULL))),
    CONSTRAINT activity_samples_continuity_reason_check CHECK ((continuity_reason = ANY (ARRAY['legacy'::text, 'start'::text, 'source-break'::text, 'time-reversal'::text, 'missing-gps'::text, 'speed'::text, 'distance'::text, 'time-gap'::text, 'antimeridian'::text, 'continuous'::text, 'supplemental'::text]))),
    CONSTRAINT activity_samples_distance_delta_m_check CHECK (((distance_delta_m >= (0)::double precision) AND (distance_delta_m < 'Infinity'::double precision))),
    CONSTRAINT activity_samples_distance_m_check CHECK ((distance_m >= (0)::double precision)),
    CONSTRAINT activity_samples_heart_rate_bpm_check CHECK ((heart_rate_bpm >= (0)::double precision)),
    CONSTRAINT activity_samples_part_no_check CHECK ((part_no >= 0)),
    CONSTRAINT activity_samples_power_w_check CHECK ((power_w >= (0)::double precision)),
    CONSTRAINT activity_samples_progress_m_check CHECK (((progress_m >= (0)::double precision) AND (progress_m < 'Infinity'::double precision))),
    CONSTRAINT activity_samples_progress_part_no_check CHECK ((progress_part_no >= 0)),
    CONSTRAINT activity_samples_progress_status_check CHECK ((progress_status = ANY (ARRAY['legacy'::text, 'start'::text, 'continuous'::text, 'estimated'::text, 'gap'::text, 'untimed'::text]))),
    CONSTRAINT activity_samples_recorded_at_ns_check CHECK (((recorded_at_ns >= 0) AND (recorded_at_ns <= 999))),
    CONSTRAINT activity_samples_sample_no_check CHECK ((sample_no >= 0)),
    CONSTRAINT activity_samples_speed_mps_check CHECK ((speed_mps >= (0)::double precision))
);

CREATE TABLE activity_uploads (
    id uuid NOT NULL,
    user_pid uuid NOT NULL,
    filename text NOT NULL,
    size_bytes bigint NOT NULL,
    created_at timestamp with time zone NOT NULL,
    status text NOT NULL,
    message text,
    activity_id uuid,
    CONSTRAINT activity_uploads_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT activity_uploads_status_check CHECK ((status = ANY (ARRAY['queued'::text, 'processing'::text, 'completed'::text, 'failed'::text, 'cancelled'::text])))
);

CREATE TABLE fitness_daily (
    user_pid uuid NOT NULL,
    day date NOT NULL,
    training_load double precision NOT NULL,
    activity_count integer NOT NULL,
    estimated_count integer NOT NULL,
    fitness double precision NOT NULL,
    fatigue double precision NOT NULL,
    form double precision NOT NULL,
    id uuid NOT NULL
);

CREATE TABLE fitness_state (
    user_pid uuid NOT NULL,
    dirty_from date,
    through_day date,
    last_error text
);

CREATE TABLE heart_rate_profiles (
    id bigint NOT NULL,
    user_pid uuid NOT NULL,
    effective_at timestamp with time zone NOT NULL,
    ceiling_1 integer,
    ceiling_2 integer,
    ceiling_3 integer,
    ceiling_4 integer,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT heart_rate_profiles_check CHECK (((num_nonnulls(ceiling_1, ceiling_2, ceiling_3, ceiling_4) = 0) OR ((num_nonnulls(ceiling_1, ceiling_2, ceiling_3, ceiling_4) = 4) AND (ceiling_1 >= 40) AND (ceiling_4 <= 240) AND (ceiling_1 < ceiling_2) AND (ceiling_2 < ceiling_3) AND (ceiling_3 < ceiling_4)))),
    CONSTRAINT heart_rate_profiles_effective_at_check CHECK ((effective_at = (date_trunc('day'::text, (effective_at AT TIME ZONE 'UTC'::text)) AT TIME ZONE 'UTC'::text)))
);

ALTER TABLE heart_rate_profiles ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME heart_rate_profiles_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE heart_rate_zone_durations (
    recording_id uuid NOT NULL,
    session_no integer NOT NULL DEFAULT -1 CHECK (session_no >= -1),
    zone integer NOT NULL,
    lower_exclusive_bpm double precision,
    upper_inclusive_bpm double precision,
    duration_seconds double precision NOT NULL,
    share_percent double precision NOT NULL,
    CONSTRAINT heart_rate_zone_durations_duration_seconds_check CHECK ((duration_seconds >= (0)::double precision)),
    CONSTRAINT heart_rate_zone_durations_share_percent_check CHECK (((share_percent >= (0)::double precision) AND (share_percent <= (100)::double precision))),
    CONSTRAINT heart_rate_zone_durations_zone_check CHECK (((zone >= 1) AND (zone <= 5)))
);

CREATE TABLE heatmap_contributions (
    activity_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    route geometry(MultiLineString,3857),
    user_pid uuid NOT NULL,
    recording_sha256 text NOT NULL,
    sport text NOT NULL,
    started_at timestamp with time zone,
    eligible boolean NOT NULL,
    west double precision,
    south double precision,
    east double precision,
    north double precision,
    CONSTRAINT heatmap_contributions_recording_sha256_check CHECK ((length(recording_sha256) = 64))
);

CREATE TABLE recording_climb_results (
    map_status text DEFAULT 'empty' NOT NULL CHECK (map_status IN ('ready','empty','unavailable')),
    map_reason text DEFAULT '' NOT NULL,
    recording_id uuid NOT NULL,
    available boolean NOT NULL,
    climb_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT recording_climb_results_climb_count_check CHECK ((climb_count >= 0))
);

CREATE TABLE recording_climbs (
    id uuid NOT NULL,
    recording_id uuid NOT NULL,
    sequence integer NOT NULL,
    first_sample integer NOT NULL,
    last_sample integer NOT NULL,
    progress_part integer NOT NULL,
    start_distance_m double precision NOT NULL,
    end_distance_m double precision NOT NULL,
    distance_m double precision NOT NULL,
    duration_seconds double precision NOT NULL,
    ascent_m double precision NOT NULL,
    gain_m double precision NOT NULL,
    average_grade_percent double precision NOT NULL,
    route_status text NOT NULL,
    route_unavailable_reason text NOT NULL,
    route geometry(MultiLineString,4326),
    route_source_part_count integer NOT NULL,
    route_source_point_count integer NOT NULL,
    route_part_count integer GENERATED ALWAYS AS (COALESCE(st_numgeometries(route), 0)) STORED,
    route_point_count integer GENERATED ALWAYS AS (COALESCE(st_npoints(route), 0)) STORED,
    display_status text GENERATED ALWAYS AS (
CASE
    WHEN ((st_numgeometries(route) > 1000) OR (st_npoints(route) > 100000)) THEN 'unavailable'::text
    ELSE route_status
END) STORED,
    display_unavailable_reason text GENERATED ALWAYS AS (
CASE
    WHEN (st_numgeometries(route) > 1000) THEN 'part_limit'::text
    WHEN (st_npoints(route) > 100000) THEN 'point_limit'::text
    ELSE route_unavailable_reason
END) STORED,
    CONSTRAINT recording_climbs_ascent_m_check CHECK ((ascent_m >= (0)::double precision)),
    CONSTRAINT recording_climbs_check CHECK ((last_sample >= first_sample)),
    CONSTRAINT recording_climbs_check1 CHECK (((route_status = 'ready'::text) = (route IS NOT NULL))),
    CONSTRAINT recording_climbs_distance_m_check CHECK ((distance_m > (0)::double precision)),
    CONSTRAINT recording_climbs_duration_seconds_check CHECK ((duration_seconds > (0)::double precision)),
    CONSTRAINT recording_climbs_first_sample_check CHECK ((first_sample >= 0)),
    CONSTRAINT recording_climbs_gain_m_check CHECK ((gain_m > (0)::double precision)),
    CONSTRAINT recording_climbs_progress_part_check CHECK ((progress_part >= 0)),
    CONSTRAINT recording_climbs_route_source_part_count_check CHECK ((route_source_part_count >= 0)),
    CONSTRAINT recording_climbs_route_source_point_count_check CHECK ((route_source_point_count >= 0)),
    CONSTRAINT recording_climbs_route_status_check CHECK ((route_status = ANY (ARRAY['ready'::text, 'empty'::text, 'unavailable'::text]))),
    CONSTRAINT recording_climbs_route_unavailable_reason_check CHECK ((route_unavailable_reason = ANY (ARRAY[''::text, 'point_limit'::text, 'part_limit'::text]))),
    CONSTRAINT recording_climbs_sequence_check CHECK ((sequence > 0))
);

CREATE TABLE recording_events (
    recording_id uuid NOT NULL,
    event_no integer NOT NULL,
    recorded_at timestamp with time zone,
    recorded_at_ns integer NOT NULL,
    kind text NOT NULL,
    event_type text NOT NULL,
    CONSTRAINT recording_events_event_no_check CHECK ((event_no >= 0)),
    CONSTRAINT recording_events_recorded_at_ns_check CHECK (((recorded_at_ns >= 0) AND (recorded_at_ns <= 999)))
);

CREATE TABLE recording_heart_rate_zones (
    recording_id uuid NOT NULL,
    effective_at timestamp with time zone,
    ceiling_1 integer,
    ceiling_2 integer,
    ceiling_3 integer,
    ceiling_4 integer,
    classified_seconds double precision NOT NULL,
    unclassified_seconds double precision NOT NULL,
    CONSTRAINT recording_heart_rate_zones_classified_seconds_check CHECK ((classified_seconds >= (0)::double precision)),
    CONSTRAINT recording_heart_rate_zones_unclassified_seconds_check CHECK ((unclassified_seconds >= (0)::double precision))
);

CREATE TABLE recording_laps (
 native_timestamp timestamp with time zone,
 native_timestamp_ns integer DEFAULT 0 NOT NULL CHECK (native_timestamp_ns BETWEEN 0 AND 999),
    recording_id uuid NOT NULL,
    lap_no integer NOT NULL,
    started_at timestamp with time zone,
    started_at_ns integer NOT NULL,
    ended_at timestamp with time zone,
    ended_at_ns integer NOT NULL,
    first_sample integer NOT NULL,
    sample_count integer NOT NULL,
    distance_m double precision,
    distance_source text,
    elapsed_seconds double precision,
    elapsed_source text,
    timer_seconds double precision,
    timer_source text,
    moving_seconds double precision,
    moving_source text,
    ascent_m double precision,
    ascent_source text,
    descent_m double precision,
    descent_source text,
    average_speed_mps double precision,
    average_heart_rate_bpm double precision,
    max_heart_rate_bpm double precision,
    energy_j double precision,
    max_speed_mps double precision,
    average_cadence_rpm double precision,
    max_cadence_rpm double precision,
    average_power_w double precision,
    max_power_w double precision,
    average_speed_source text,
    average_heart_rate_source text,
    max_heart_rate_source text,
    energy_source text,
    max_speed_source text,
    average_cadence_source text,
    max_cadence_source text,
    average_power_source text,
    max_power_source text,
    CONSTRAINT recording_laps_average_cadence_rpm_check CHECK ((average_cadence_rpm >= (0)::double precision)),
    CONSTRAINT recording_laps_average_power_w_check CHECK ((average_power_w >= (0)::double precision)),
    CONSTRAINT recording_laps_ended_at_ns_check CHECK (((ended_at_ns >= 0) AND (ended_at_ns <= 999))),
    CONSTRAINT recording_laps_energy_j_check CHECK ((energy_j >= (0)::double precision)),
    CONSTRAINT recording_laps_first_sample_check CHECK ((first_sample >= 0)),
    CONSTRAINT recording_laps_lap_no_check CHECK ((lap_no >= 0)),
    CONSTRAINT recording_laps_max_cadence_rpm_check CHECK ((max_cadence_rpm >= (0)::double precision)),
    CONSTRAINT recording_laps_max_power_w_check CHECK ((max_power_w >= (0)::double precision)),
    CONSTRAINT recording_laps_max_speed_mps_check CHECK ((max_speed_mps >= (0)::double precision)),
    CONSTRAINT recording_laps_sample_count_check CHECK ((sample_count >= 0)),
    CONSTRAINT recording_laps_started_at_ns_check CHECK (((started_at_ns >= 0) AND (started_at_ns <= 999)))
);

CREATE TABLE recording_sessions (
 native_timestamp timestamp with time zone,
 native_timestamp_ns integer DEFAULT 0 NOT NULL CHECK (native_timestamp_ns BETWEEN 0 AND 999),
    recording_id uuid NOT NULL,
    session_no integer NOT NULL CHECK (session_no >= 0),
    native_index integer CHECK (native_index BETWEEN 0 AND 65534),
    native_first_lap integer CHECK (native_first_lap BETWEEN 0 AND 65534),
    native_lap_count integer CHECK (native_lap_count BETWEEN 0 AND 65534),
    source_sport text NOT NULL,
    source_subsport text NOT NULL,
    sport text NOT NULL,
    indoor boolean,
    virtual boolean,
    outdoor boolean,
    assisted boolean,
    bounds_conflict boolean NOT NULL DEFAULT false,
    started_at timestamp with time zone,
    started_at_ns integer NOT NULL CHECK (started_at_ns BETWEEN 0 AND 999),
    ended_at timestamp with time zone,
    ended_at_ns integer NOT NULL CHECK (ended_at_ns BETWEEN 0 AND 999),
    first_sample integer NOT NULL CHECK (first_sample >= 0),
    sample_count integer NOT NULL CHECK (sample_count >= 0),
    first_lap integer NOT NULL CHECK (first_lap >= 0),
    lap_count integer NOT NULL CHECK (lap_count >= 0),
    first_event integer NOT NULL CHECK (first_event >= 0),
    event_count integer NOT NULL CHECK (event_count >= 0),
    distance_m double precision CHECK (distance_m >= 0),
    distance_source text,
    elapsed_seconds double precision CHECK (elapsed_seconds >= 0),
    elapsed_source text,
    timer_seconds double precision CHECK (timer_seconds >= 0),
    timer_source text,
    moving_seconds double precision CHECK (moving_seconds >= 0),
    moving_source text,
    ascent_m double precision CHECK (ascent_m >= 0),
    ascent_source text,
    descent_m double precision CHECK (descent_m >= 0),
    descent_source text,
    average_speed_mps double precision CHECK (average_speed_mps >= 0),
    average_speed_source text,
    average_heart_rate_bpm double precision CHECK (average_heart_rate_bpm >= 0),
    average_heart_rate_source text,
    max_heart_rate_bpm double precision CHECK (max_heart_rate_bpm >= 0),
    max_heart_rate_source text,
    energy_j double precision CHECK (energy_j >= 0),
    energy_source text,
    max_speed_mps double precision CHECK (max_speed_mps >= 0),
    max_speed_source text,
    average_cadence_rpm double precision CHECK (average_cadence_rpm >= 0),
    average_cadence_source text,
    max_cadence_rpm double precision CHECK (max_cadence_rpm >= 0),
    max_cadence_source text,
    average_power_w double precision CHECK (average_power_w >= 0),
    average_power_source text,
    max_power_w double precision CHECK (max_power_w >= 0),
    max_power_source text,
    PRIMARY KEY (recording_id, session_no)
);

CREATE TABLE recording_match_summaries (
    map_status text DEFAULT 'empty' NOT NULL CHECK (map_status IN ('ready','empty','unavailable')),
    map_reason text DEFAULT '' NOT NULL,
    recording_id uuid NOT NULL,
    activity_id uuid NOT NULL,
    user_pid uuid NOT NULL,
    recording_sha256 text NOT NULL,
    effort_count integer NOT NULL,
    matching_complete boolean NOT NULL,
    playback_complete boolean NOT NULL,
    playback_populated boolean NOT NULL,
    calculated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    segment_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT recording_match_summaries_effort_count_check CHECK ((effort_count >= 0)),
    CONSTRAINT recording_match_summaries_recording_sha256_check CHECK ((length(recording_sha256) = 64)),
    CONSTRAINT recording_match_summaries_segment_count_check CHECK ((segment_count >= 0))
);

CREATE TABLE recording_route_displays (
    recording_id uuid NOT NULL,
    source_part_count integer NOT NULL,
    source_point_count integer NOT NULL,
    simplified boolean NOT NULL,
    route geometry(MultiLineString,4326),
    part_count integer GENERATED ALWAYS AS (COALESCE(st_numgeometries(route), 0)) STORED,
    point_count integer GENERATED ALWAYS AS (COALESCE(st_npoints(route), 0)) STORED,
    status text GENERATED ALWAYS AS (
CASE
    WHEN (COALESCE(st_numgeometries(route), 0) = 0) THEN 'empty'::text
    WHEN ((st_numgeometries(route) > 1000) OR (st_npoints(route) > 100000)) THEN 'unavailable'::text
    ELSE 'ready'::text
END) STORED,
    unavailable_reason text GENERATED ALWAYS AS (
CASE
    WHEN (st_numgeometries(route) > 1000) THEN 'part_limit'::text
    WHEN (st_npoints(route) > 100000) THEN 'point_limit'::text
    ELSE ''::text
END) STORED,
    CONSTRAINT recording_route_displays_source_part_count_check CHECK ((source_part_count >= 0)),
    CONSTRAINT recording_route_displays_source_point_count_check CHECK ((source_point_count >= 0))
);

CREATE TABLE recording_views (
    recording_id uuid NOT NULL
);

CREATE TABLE recordings (
    id uuid NOT NULL,
    user_pid uuid NOT NULL,
    source_sha256 character varying(64) NOT NULL,
    source_uri text NOT NULL,
    original_filename text NOT NULL,
    sha256 character varying(64) NOT NULL,
    kind text NOT NULL,
    type_vocabulary text NOT NULL,
    type_provider text NOT NULL,
    source_sport text NOT NULL,
    source_subsport text NOT NULL,
    provider_sport_type text NOT NULL,
    provider_legacy_type text NOT NULL,
    provider_trainer boolean,
    title text NOT NULL,
    started_at timestamp with time zone,
    started_at_ns integer DEFAULT 0 NOT NULL,
    ended_at timestamp with time zone,
    ended_at_ns integer DEFAULT 0 NOT NULL,
    utc_offset_seconds integer,
    timezone text,
    location_name text,
    location_source text,
    sport text NOT NULL,
    indoor boolean,
    virtual boolean,
    outdoor boolean,
    assisted boolean,
    distance_m double precision,
    distance_source text,
    elapsed_seconds double precision,
    elapsed_source text,
    timer_seconds double precision,
    timer_source text,
    moving_seconds double precision,
    moving_source text,
    ascent_m double precision,
    ascent_source text,
    descent_m double precision,
    descent_source text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    metadata_uri text,
    metadata_sha256 character varying(64),
    stage integer DEFAULT 4 NOT NULL,
    average_speed_mps double precision,
    average_speed_source text,
    max_speed_mps double precision,
    max_speed_source text,
    average_heart_rate_bpm double precision,
    average_heart_rate_source text,
    max_heart_rate_bpm double precision,
    max_heart_rate_source text,
    average_cadence_rpm double precision,
    average_cadence_source text,
    max_cadence_rpm double precision,
    max_cadence_source text,
    average_power_w double precision,
    average_power_source text,
    max_power_w double precision,
    max_power_source text,
    native_started_at timestamp with time zone,
    native_timestamp timestamp with time zone,
    started_at_source text,
    ended_at_source text,
    timing_bounds_conflict boolean DEFAULT false NOT NULL,
    timing_elapsed_conflict boolean DEFAULT false NOT NULL,
    source text DEFAULT ''::text NOT NULL,
    source_id text DEFAULT ''::text NOT NULL,
    energy_j double precision,
    energy_source text,
    lap_count integer DEFAULT 0 NOT NULL,
    session_count integer DEFAULT 0 NOT NULL CHECK (session_count >= 0),
    CONSTRAINT recording_metadata_reference CHECK ((((metadata_uri IS NULL) AND (metadata_sha256 IS NULL)) OR ((metadata_uri IS NOT NULL) AND (metadata_uri <> ''::text) AND (metadata_sha256 IS NOT NULL) AND ((metadata_sha256)::text ~ '^[a-f0-9]{64}$'::text)))),
    CONSTRAINT recordings_ascent_m_check CHECK ((ascent_m >= (0)::double precision)),
    CONSTRAINT recordings_average_cadence_rpm_check CHECK ((average_cadence_rpm >= (0)::double precision)),
    CONSTRAINT recordings_average_heart_rate_bpm_check CHECK ((average_heart_rate_bpm >= (0)::double precision)),
    CONSTRAINT recordings_average_power_w_check CHECK ((average_power_w >= (0)::double precision)),
    CONSTRAINT recordings_average_speed_mps_check CHECK ((average_speed_mps >= (0)::double precision)),
    CONSTRAINT recordings_descent_m_check CHECK ((descent_m >= (0)::double precision)),
    CONSTRAINT recordings_distance_m_check CHECK ((distance_m >= (0)::double precision)),
    CONSTRAINT recordings_elapsed_seconds_check CHECK ((elapsed_seconds >= (0)::double precision)),
    CONSTRAINT recordings_ended_at_ns_check CHECK (((ended_at_ns >= 0) AND (ended_at_ns <= 999))),
    CONSTRAINT recordings_energy_j_check CHECK ((energy_j >= (0)::double precision)),
    CONSTRAINT recordings_kind_check CHECK ((kind = ANY (ARRAY['activity'::text, 'route'::text]))),
    CONSTRAINT recordings_lap_count_check CHECK ((lap_count >= 0)),
    CONSTRAINT recordings_max_cadence_rpm_check CHECK ((max_cadence_rpm >= (0)::double precision)),
    CONSTRAINT recordings_max_heart_rate_bpm_check CHECK ((max_heart_rate_bpm >= (0)::double precision)),
    CONSTRAINT recordings_max_power_w_check CHECK ((max_power_w >= (0)::double precision)),
    CONSTRAINT recordings_max_speed_mps_check CHECK ((max_speed_mps >= (0)::double precision)),
    CONSTRAINT recordings_moving_seconds_check CHECK ((moving_seconds >= (0)::double precision)),
    CONSTRAINT recordings_sha256_check CHECK (((sha256)::text ~ '^[a-f0-9]{64}$'::text)),
    CONSTRAINT recordings_source_sha256_check CHECK (((source_sha256)::text ~ '^[a-f0-9]{64}$'::text)),
    CONSTRAINT recordings_sport_check CHECK ((sport <> ''::text)),
    CONSTRAINT recordings_stage_check CHECK (((stage >= 1) AND (stage <= 4))),
    CONSTRAINT recordings_started_at_ns_check CHECK (((started_at_ns >= 0) AND (started_at_ns <= 999))),
    CONSTRAINT recordings_timer_seconds_check CHECK ((timer_seconds >= (0)::double precision)),
    CONSTRAINT recordings_title_check CHECK ((title <> ''::text)),
    CONSTRAINT recordings_utc_offset_seconds_check CHECK (((utc_offset_seconds >= '-50400'::integer) AND (utc_offset_seconds <= 50400)))
);

CREATE TABLE route_parts (
    recording_id uuid NOT NULL,
    part_no integer NOT NULL,
    first_sample integer NOT NULL,
    last_sample integer NOT NULL,
    sample_count integer NOT NULL,
    route geometry(LineString,4326) NOT NULL,
    CONSTRAINT route_parts_sample_count_check CHECK ((sample_count >= 2))
);

CREATE TABLE segment_awards (
    effort_id uuid NOT NULL,
    kind text NOT NULL,
    activity_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    segment_id uuid NOT NULL,
    user_pid uuid NOT NULL,
    started_at timestamp with time zone NOT NULL,
    started_at_ns integer DEFAULT 0 NOT NULL,
    duration_seconds double precision NOT NULL,
    CONSTRAINT segment_awards_kind_check CHECK ((kind = ANY (ARRAY['first'::text, 'personal-best'::text, 'matched-best'::text]))),
    CONSTRAINT segment_awards_started_at_ns_check CHECK (((started_at_ns >= 0) AND (started_at_ns <= 999)))
);

CREATE TABLE segment_effort_points (
    effort_id uuid NOT NULL,
    point_no integer NOT NULL,
    progress double precision NOT NULL,
    elapsed_seconds double precision NOT NULL,
    latitude double precision NOT NULL,
    longitude double precision NOT NULL,
    elevation_m double precision,
    heart_rate_bpm double precision,
    power_w double precision,
    speed_mps double precision,
    sample_no integer,
    cadence_rpm double precision,
    break_before boolean DEFAULT false NOT NULL,
    CONSTRAINT segment_effort_points_elapsed_seconds_check CHECK ((elapsed_seconds >= (0)::double precision)),
    CONSTRAINT segment_effort_points_latitude_check CHECK (((latitude >= ('-90'::integer)::double precision) AND (latitude <= (90)::double precision))),
    CONSTRAINT segment_effort_points_longitude_check CHECK (((longitude >= ('-180'::integer)::double precision) AND (longitude <= (180)::double precision))),
    CONSTRAINT segment_effort_points_point_no_check CHECK (((point_no >= 0) AND (point_no <= 1999))),
    CONSTRAINT segment_effort_points_progress_check CHECK (((progress >= (0)::double precision) AND (progress <= (1)::double precision))),
    CONSTRAINT segment_effort_points_sample_no_check CHECK ((sample_no >= 0))
);

CREATE TABLE segment_effort_views (
    effort_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    point_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT segment_effort_views_point_count_check CHECK (((point_count >= 0) AND (point_count <= 2000)))
);

CREATE TABLE segment_efforts (
    id uuid NOT NULL,
    segment_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    first_sample integer NOT NULL,
    last_sample integer NOT NULL,
    distance_m double precision NOT NULL,
    duration_seconds double precision,
    ascent_m double precision,
    average_grade_percent double precision,
    activity_id uuid NOT NULL,
    user_pid uuid NOT NULL,
    started_at timestamp with time zone,
    started_at_ns integer DEFAULT 0 NOT NULL,
    max_heart_rate_bpm double precision,
    CONSTRAINT segment_efforts_ascent_m_check CHECK (((ascent_m >= (0)::double precision) AND (ascent_m < 'Infinity'::double precision))),
    CONSTRAINT segment_efforts_average_grade_percent_check CHECK (((average_grade_percent > '-Infinity'::double precision) AND (average_grade_percent < 'Infinity'::double precision))),
    CONSTRAINT segment_efforts_check CHECK ((last_sample > first_sample)),
    CONSTRAINT segment_efforts_distance_m_check CHECK ((distance_m >= (0)::double precision)),
    CONSTRAINT segment_efforts_duration_seconds_check CHECK ((duration_seconds > (0)::double precision)),
    CONSTRAINT segment_efforts_started_at_ns_check CHECK (((started_at_ns >= 0) AND (started_at_ns <= 999)))
);

CREATE TABLE segment_match_results (
    route geometry(MultiLineString,4326),
    route_source_part_count integer DEFAULT 0 NOT NULL CHECK (route_source_part_count >= 0),
    route_source_point_count integer DEFAULT 0 NOT NULL CHECK (route_source_point_count >= 0),
    recording_id uuid NOT NULL,
    segment_id uuid NOT NULL,
    effort_count integer DEFAULT 0 NOT NULL,
    best_effort_id uuid,
    peak_heart_rate_bpm double precision,
    trend text,
    CONSTRAINT segment_match_results_effort_count_check CHECK ((effort_count >= 0)),
    CONSTRAINT segment_match_results_trend_check CHECK ((trend = ANY (ARRAY['faster'::text, 'slower'::text, 'steady'::text])))
);

CREATE TABLE segment_points (
    segment_id uuid NOT NULL,
    point_no integer NOT NULL,
    latitude double precision NOT NULL,
    longitude double precision NOT NULL,
    elevation_m double precision,
    distance_meters double precision NOT NULL CHECK (distance_meters >= 0),
    CONSTRAINT segment_points_latitude_check CHECK (((latitude >= ('-90'::integer)::double precision) AND (latitude <= (90)::double precision))),
    CONSTRAINT segment_points_longitude_check CHECK (((longitude >= ('-180'::integer)::double precision) AND (longitude <= (180)::double precision))),
    CONSTRAINT segment_points_point_no_check CHECK ((point_no >= 0))
);

CREATE TABLE segment_standings (
    effort_id uuid NOT NULL,
    rank integer NOT NULL,
    activity_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    segment_id uuid NOT NULL,
    user_pid uuid NOT NULL,
    started_at timestamp with time zone,
    started_at_ns integer DEFAULT 0 NOT NULL,
    duration_seconds double precision NOT NULL,
    CONSTRAINT segment_standings_rank_check CHECK ((rank > 0)),
    CONSTRAINT segment_standings_started_at_ns_check CHECK (((started_at_ns >= 0) AND (started_at_ns <= 999)))
);

CREATE TABLE segment_summaries (
    segment_id uuid NOT NULL,
    user_pid uuid NOT NULL,
    effort_count integer NOT NULL,
    timed_effort_count integer NOT NULL,
    best_seconds double precision,
    calculated_at timestamp with time zone NOT NULL,
    CONSTRAINT segment_summaries_best_seconds_check CHECK (((best_seconds > (0)::double precision) AND (best_seconds < 'Infinity'::double precision))),
    CONSTRAINT segment_summaries_check CHECK (((timed_effort_count >= 0) AND (timed_effort_count <= effort_count))),
    CONSTRAINT segment_summaries_check1 CHECK (((timed_effort_count = 0) = (best_seconds IS NULL))),
    CONSTRAINT segment_summaries_effort_count_check CHECK ((effort_count >= 0))
);

CREATE TABLE segments (
    processing_status text DEFAULT 'pending' NOT NULL CHECK (processing_status IN ('pending','ready','failed','cancelled')),
    id uuid NOT NULL,
    user_pid uuid NOT NULL,
    sha256 text NOT NULL,
    source_uri text NOT NULL,
    original_filename text NOT NULL,
    format text NOT NULL,
    title text NOT NULL,
    mode text DEFAULT 'xc'::text NOT NULL,
    starred boolean DEFAULT false NOT NULL,
    distance_meters double precision NOT NULL,
    elevation_change_m double precision,
    average_grade_percent double precision,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT segments_distance_meters_check CHECK ((distance_meters > (0)::double precision)),
    CONSTRAINT segments_format_check CHECK ((format = ANY (ARRAY['gpx'::text, 'tcx'::text]))),
    CONSTRAINT segments_mode_check CHECK ((mode = ANY (ARRAY['xc'::text, 'dh'::text]))),
    CONSTRAINT segments_sha256_check CHECK ((length(sha256) = 64)),
    CONSTRAINT segments_title_check CHECK (((length(title) >= 1) AND (length(title) <= 255)))
);

CREATE TABLE strava_connections (
    id uuid NOT NULL,
    user_id bigint NOT NULL,
    app_id text NOT NULL,
    link_id uuid NOT NULL,
    connection_id uuid NOT NULL,
    athlete_id bigint NOT NULL,
    generation bigint NOT NULL,
    connected_at timestamp with time zone DEFAULT now() NOT NULL,
    backfill_pending boolean DEFAULT true NOT NULL,
    CONSTRAINT strava_connections_athlete_id_check CHECK ((athlete_id > 0)),
    CONSTRAINT strava_connections_generation_check CHECK ((generation > 0))
);

CREATE TABLE strava_receipts (
    id uuid NOT NULL,
    delivery_id uuid NOT NULL,
    event_id uuid NOT NULL,
    app_id text NOT NULL,
    user_pid uuid NOT NULL,
    payload bytea NOT NULL,
    payload_sha256 text NOT NULL,
    workflow_id text NOT NULL,
    response bytea,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE strava_user_authorizations (
    id uuid NOT NULL,
    user_id bigint NOT NULL,
    app_id text NOT NULL,
    authorization_id text NOT NULL,
    state_hash text NOT NULL,
    browser_hash text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    completed boolean DEFAULT false NOT NULL
);

CREATE TABLE users (
    id bigint NOT NULL,
    pid uuid NOT NULL,
    email text NOT NULL,
    name text NOT NULL,
    oidc_issuer text NOT NULL,
    oidc_subject text NOT NULL,
    is_admin boolean DEFAULT false NOT NULL,
    disabled boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    unit_system text DEFAULT 'imperial'::text NOT NULL,
    CONSTRAINT users_unit_system_check CHECK ((unit_system = ANY (ARRAY['metric'::text, 'imperial'::text, 'mixed'::text])))
);

ALTER TABLE users ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

ALTER TABLE activities
    ADD CONSTRAINT activities_pkey PRIMARY KEY (id);

ALTER TABLE activity_achievement_highlights
    ADD CONSTRAINT activity_achievement_highlights_pkey PRIMARY KEY (activity_id, "position");

ALTER TABLE activity_achievements
    ADD CONSTRAINT activity_achievements_pkey PRIMARY KEY (activity_id);

ALTER TABLE activity_chart_points
    ADD CONSTRAINT activity_chart_points_pkey PRIMARY KEY (recording_id, point_no);

ALTER TABLE activities
    ADD CONSTRAINT activity_id_owner UNIQUE (id, user_pid);

ALTER TABLE activity_loads
    ADD CONSTRAINT activity_loads_pkey PRIMARY KEY (activity_id);

ALTER TABLE activity_map_images
    ADD CONSTRAINT activity_map_images_pkey PRIMARY KEY (activity_id, theme);

ALTER TABLE activity_samples
    ADD CONSTRAINT activity_samples_pkey PRIMARY KEY (recording_id, sample_no);

ALTER TABLE activity_uploads
    ADD CONSTRAINT activity_uploads_pkey PRIMARY KEY (id);

ALTER TABLE fitness_daily
    ADD CONSTRAINT fitness_daily_owner_day_key UNIQUE (user_pid, day);

ALTER TABLE fitness_daily
    ADD CONSTRAINT fitness_daily_pkey PRIMARY KEY (id);

ALTER TABLE fitness_state
    ADD CONSTRAINT fitness_state_pkey PRIMARY KEY (user_pid);

ALTER TABLE heart_rate_profiles
    ADD CONSTRAINT heart_rate_profiles_pkey PRIMARY KEY (id);

ALTER TABLE heart_rate_profiles
    ADD CONSTRAINT heart_rate_profiles_user_pid_effective_at_key UNIQUE (user_pid, effective_at);

ALTER TABLE heart_rate_zone_durations
    ADD CONSTRAINT heart_rate_zone_durations_pkey PRIMARY KEY (recording_id, session_no, zone);

ALTER TABLE heatmap_contributions
    ADD CONSTRAINT heatmap_contributions_pkey PRIMARY KEY (activity_id);

ALTER TABLE recording_climb_results
    ADD CONSTRAINT recording_climb_results_pkey PRIMARY KEY (recording_id);

ALTER TABLE recording_climbs
    ADD CONSTRAINT recording_climbs_pkey PRIMARY KEY (id);

ALTER TABLE recording_climbs
    ADD CONSTRAINT recording_climbs_recording_id_sequence_key UNIQUE (recording_id, sequence);

ALTER TABLE recording_events
    ADD CONSTRAINT recording_events_pkey PRIMARY KEY (recording_id, event_no);

ALTER TABLE recording_heart_rate_zones
    ADD CONSTRAINT recording_heart_rate_zones_pkey PRIMARY KEY (recording_id);

ALTER TABLE recording_laps
    ADD CONSTRAINT recording_laps_pkey PRIMARY KEY (recording_id, lap_no);

ALTER TABLE recording_match_summaries
    ADD CONSTRAINT recording_match_summaries_pkey PRIMARY KEY (recording_id);

ALTER TABLE recording_route_displays
    ADD CONSTRAINT recording_route_displays_pkey PRIMARY KEY (recording_id);

ALTER TABLE recording_views
    ADD CONSTRAINT recording_views_pkey PRIMARY KEY (recording_id);

ALTER TABLE recordings
    ADD CONSTRAINT recordings_id_user_pid_source_sha256_key UNIQUE (id, user_pid, source_sha256);

ALTER TABLE recordings
    ADD CONSTRAINT recordings_pkey PRIMARY KEY (id);

ALTER TABLE route_parts
    ADD CONSTRAINT route_parts_pkey PRIMARY KEY (recording_id, part_no);

ALTER TABLE segment_awards
    ADD CONSTRAINT segment_awards_pkey PRIMARY KEY (effort_id);

ALTER TABLE segment_effort_points
    ADD CONSTRAINT segment_effort_points_pkey PRIMARY KEY (effort_id, point_no);

ALTER TABLE segment_effort_views
    ADD CONSTRAINT segment_effort_views_pkey PRIMARY KEY (effort_id);

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_pkey PRIMARY KEY (id);

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_recording_id_segment_id_first_sample_last_s_key UNIQUE (recording_id, segment_id, first_sample, last_sample);

ALTER TABLE segment_match_results
    ADD CONSTRAINT segment_match_results_pkey PRIMARY KEY (recording_id, segment_id);

ALTER TABLE segment_points
    ADD CONSTRAINT segment_points_pkey PRIMARY KEY (segment_id, point_no);

ALTER TABLE segment_standings
    ADD CONSTRAINT segment_standings_pkey PRIMARY KEY (effort_id);

ALTER TABLE segment_summaries
    ADD CONSTRAINT segment_summaries_pkey PRIMARY KEY (segment_id);

ALTER TABLE segments
    ADD CONSTRAINT segments_pkey PRIMARY KEY (id);

ALTER TABLE segments
    ADD CONSTRAINT segments_user_pid_sha256_key UNIQUE (user_pid, sha256);

ALTER TABLE strava_connections
    ADD CONSTRAINT strava_connections_app_id_link_id_key UNIQUE (app_id, link_id);

ALTER TABLE strava_connections
    ADD CONSTRAINT strava_connections_app_id_user_id_key UNIQUE (app_id, user_id);

ALTER TABLE strava_connections
    ADD CONSTRAINT strava_connections_pkey PRIMARY KEY (id);

ALTER TABLE strava_receipts
    ADD CONSTRAINT strava_receipts_delivery_id_key UNIQUE (delivery_id);

ALTER TABLE strava_receipts
    ADD CONSTRAINT strava_receipts_pkey PRIMARY KEY (id);

ALTER TABLE strava_user_authorizations
    ADD CONSTRAINT strava_user_authorizations_app_id_user_id_key UNIQUE (app_id, user_id);

ALTER TABLE strava_user_authorizations
    ADD CONSTRAINT strava_user_authorizations_pkey PRIMARY KEY (id);

ALTER TABLE users
    ADD CONSTRAINT users_email_key UNIQUE (email);

ALTER TABLE users
    ADD CONSTRAINT users_pid_key UNIQUE (pid);

ALTER TABLE users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);

CREATE INDEX activities_user_source ON activities USING btree (user_pid, source, source_id);

CREATE INDEX activities_visible_owner_started ON activities USING btree (user_pid, started_at DESC NULLS LAST, id DESC) WHERE (deleted_at IS NULL);

CREATE INDEX activity_achievements_recording ON activity_achievements USING btree (recording_id);

CREATE INDEX activity_loads_owner_day ON activity_loads USING btree (user_pid, day);

CREATE INDEX activity_uploads_owner_created ON activity_uploads USING btree (user_pid, created_at DESC, id DESC);

CREATE UNIQUE INDEX activity_user_pid_sha256 ON activities USING btree (user_pid, sha256);

CREATE INDEX activity_user_pid_started_at_id ON activities USING btree (user_pid, started_at DESC NULLS LAST, id DESC);

CREATE INDEX heatmap_contributions_owner ON heatmap_contributions USING btree (user_pid, sport, started_at) WHERE eligible;

CREATE INDEX heatmap_contributions_route ON heatmap_contributions USING gist (route);

CREATE INDEX recording_match_summaries_activity ON recording_match_summaries USING btree (activity_id);

CREATE INDEX recording_match_summaries_owner ON recording_match_summaries USING btree (user_pid);

CREATE INDEX recordings_owner_source ON recordings USING btree (user_pid, source_sha256);

CREATE INDEX route_parts_route_gist ON route_parts USING gist (route);

CREATE INDEX segment_awards_activity ON segment_awards USING btree (activity_id, started_at, started_at_ns, effort_id);

CREATE INDEX segment_awards_owner_chronology ON segment_awards USING btree (user_pid, segment_id, started_at, started_at_ns);

CREATE INDEX segment_awards_owner_segment ON segment_awards USING btree (user_pid, segment_id);

CREATE INDEX segment_awards_recording ON segment_awards USING btree (recording_id);

CREATE INDEX segment_effort_views_recording ON segment_effort_views USING btree (recording_id);

CREATE INDEX segment_efforts_activity ON segment_efforts USING btree (activity_id);

CREATE INDEX segment_efforts_owner_chronology ON segment_efforts USING btree (segment_id, user_pid, started_at, started_at_ns, id);

CREATE INDEX segment_efforts_recording ON segment_efforts USING btree (recording_id, first_sample, id);

CREATE INDEX segment_efforts_recording_runs ON segment_efforts USING btree (recording_id, segment_id, first_sample, last_sample, id);

CREATE INDEX segment_efforts_segment_duration ON segment_efforts USING btree (segment_id, duration_seconds, id);

CREATE INDEX segment_match_results_best_effort ON segment_match_results USING btree (best_effort_id) WHERE (best_effort_id IS NOT NULL);

CREATE INDEX segment_standings_owner_segment ON segment_standings USING btree (user_pid, segment_id, started_at, started_at_ns);

CREATE INDEX segment_standings_recording ON segment_standings USING btree (recording_id);

CREATE INDEX segments_owner_created ON segments USING btree (user_pid, created_at DESC, id DESC);

CREATE UNIQUE INDEX user_oidc_issuer_oidc_subject ON users USING btree (oidc_issuer, oidc_subject);

ALTER TABLE activities
    ADD CONSTRAINT activities_recording_id_user_pid_sha256_fkey FOREIGN KEY (recording_id, user_pid, sha256) REFERENCES recordings(id, user_pid, source_sha256);

ALTER TABLE activities
    ADD CONSTRAINT activities_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE activity_achievement_highlights
    ADD CONSTRAINT activity_achievement_highlights_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activity_achievements(activity_id) ON DELETE CASCADE;

ALTER TABLE activity_achievements
    ADD CONSTRAINT activity_achievements_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE;

ALTER TABLE activity_chart_points
    ADD CONSTRAINT activity_chart_points_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recording_views(recording_id) ON DELETE CASCADE;

ALTER TABLE activity_chart_points
    ADD CONSTRAINT activity_chart_points_recording_id_sample_no_fkey FOREIGN KEY (recording_id, sample_no) REFERENCES activity_samples(recording_id, sample_no);

ALTER TABLE activity_loads
    ADD CONSTRAINT activity_loads_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities(id);

ALTER TABLE activity_loads
    ADD CONSTRAINT activity_loads_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id);

ALTER TABLE activity_loads
    ADD CONSTRAINT activity_loads_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE activity_map_images
    ADD CONSTRAINT activity_map_images_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE;

ALTER TABLE activity_map_images
    ADD CONSTRAINT activity_map_images_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE activity_samples
    ADD CONSTRAINT activity_samples_recording_id_distance_previous_sample_fkey FOREIGN KEY (recording_id, distance_previous_sample) REFERENCES activity_samples(recording_id, sample_no);

ALTER TABLE activity_samples
    ADD CONSTRAINT activity_samples_recording_id_elevation_previous_sample_fkey FOREIGN KEY (recording_id, elevation_previous_sample) REFERENCES activity_samples(recording_id, sample_no);

ALTER TABLE activity_samples
    ADD CONSTRAINT activity_samples_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE activity_samples
    ADD CONSTRAINT activity_samples_recording_id_gps_previous_sample_fkey FOREIGN KEY (recording_id, gps_previous_sample) REFERENCES activity_samples(recording_id, sample_no);

ALTER TABLE activity_uploads
    ADD CONSTRAINT activity_uploads_activity_id_user_pid_fkey FOREIGN KEY (activity_id, user_pid) REFERENCES activities(id, user_pid) ON DELETE SET NULL (activity_id);

ALTER TABLE activity_uploads
    ADD CONSTRAINT activity_uploads_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE fitness_daily
    ADD CONSTRAINT fitness_daily_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE fitness_state
    ADD CONSTRAINT fitness_state_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE heart_rate_profiles
    ADD CONSTRAINT heart_rate_profiles_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid) ON DELETE CASCADE;

ALTER TABLE heart_rate_zone_durations
    ADD CONSTRAINT heart_rate_zone_durations_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recording_heart_rate_zones(recording_id) ON DELETE CASCADE;

ALTER TABLE heatmap_contributions
    ADD CONSTRAINT heatmap_contributions_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE;

ALTER TABLE heatmap_contributions
    ADD CONSTRAINT heatmap_contributions_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_climb_results
    ADD CONSTRAINT recording_climb_results_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_climbs
    ADD CONSTRAINT recording_climbs_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recording_climb_results(recording_id) ON DELETE CASCADE;

ALTER TABLE recording_events
    ADD CONSTRAINT recording_events_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_heart_rate_zones
    ADD CONSTRAINT recording_heart_rate_zones_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_laps
    ADD CONSTRAINT recording_laps_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_sessions
    ADD CONSTRAINT recording_sessions_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_match_summaries
    ADD CONSTRAINT recording_match_summaries_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE;

ALTER TABLE recording_match_summaries
    ADD CONSTRAINT recording_match_summaries_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_route_displays
    ADD CONSTRAINT recording_route_displays_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recording_views
    ADD CONSTRAINT recording_views_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE recordings
    ADD CONSTRAINT recordings_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE route_parts
    ADD CONSTRAINT route_parts_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE segment_awards
    ADD CONSTRAINT segment_awards_effort_id_fkey FOREIGN KEY (effort_id) REFERENCES segment_efforts(id) ON DELETE CASCADE;

ALTER TABLE segment_effort_points
    ADD CONSTRAINT segment_effort_points_effort_id_fkey FOREIGN KEY (effort_id) REFERENCES segment_effort_views(effort_id) ON DELETE CASCADE;

ALTER TABLE segment_effort_views
    ADD CONSTRAINT segment_effort_views_effort_id_fkey FOREIGN KEY (effort_id) REFERENCES segment_efforts(id) ON DELETE CASCADE;

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_recording_id_first_sample_fkey FOREIGN KEY (recording_id, first_sample) REFERENCES activity_samples(recording_id, sample_no);

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_recording_id_last_sample_fkey FOREIGN KEY (recording_id, last_sample) REFERENCES activity_samples(recording_id, sample_no);

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_result FOREIGN KEY (recording_id, segment_id) REFERENCES segment_match_results(recording_id, segment_id) ON DELETE CASCADE;

ALTER TABLE segment_efforts
    ADD CONSTRAINT segment_efforts_segment_id_fkey FOREIGN KEY (segment_id) REFERENCES segments(id) ON DELETE CASCADE;

ALTER TABLE segment_match_results
    ADD CONSTRAINT segment_match_results_best_effort_id_fkey FOREIGN KEY (best_effort_id) REFERENCES segment_efforts(id) ON DELETE SET NULL;

ALTER TABLE segment_match_results
    ADD CONSTRAINT segment_match_results_recording_id_fkey FOREIGN KEY (recording_id) REFERENCES recordings(id) ON DELETE CASCADE;

ALTER TABLE segment_match_results
    ADD CONSTRAINT segment_match_results_segment_id_fkey FOREIGN KEY (segment_id) REFERENCES segments(id) ON DELETE CASCADE;

ALTER TABLE segment_points
    ADD CONSTRAINT segment_points_segment_id_fkey FOREIGN KEY (segment_id) REFERENCES segments(id) ON DELETE CASCADE;

ALTER TABLE segment_standings
    ADD CONSTRAINT segment_standings_effort_id_fkey FOREIGN KEY (effort_id) REFERENCES segment_efforts(id) ON DELETE CASCADE;

ALTER TABLE segment_summaries
    ADD CONSTRAINT segment_summaries_segment_id_fkey FOREIGN KEY (segment_id) REFERENCES segments(id) ON DELETE CASCADE;

ALTER TABLE segments
    ADD CONSTRAINT segments_user_pid_fkey FOREIGN KEY (user_pid) REFERENCES users(pid);

ALTER TABLE strava_connections
    ADD CONSTRAINT strava_connections_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);

ALTER TABLE strava_user_authorizations
    ADD CONSTRAINT strava_user_authorizations_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id);

CREATE TABLE segment_yearly_bests (
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 user_pid uuid NOT NULL,
 year integer NOT NULL,
 effort_id uuid NOT NULL REFERENCES segment_efforts(id) ON DELETE CASCADE,
 activity_id uuid NOT NULL,
 recording_id uuid NOT NULL,
 started_at timestamp with time zone NOT NULL,
 started_at_ns integer NOT NULL CHECK (started_at_ns BETWEEN 0 AND 999),
 duration_seconds double precision NOT NULL CHECK (duration_seconds > 0 AND duration_seconds < 'Infinity'),
 improvement_previous_seconds double precision,
 improvement_first_seconds double precision NOT NULL,
 PRIMARY KEY (segment_id,year)
);
CREATE INDEX segment_yearly_bests_activity ON segment_yearly_bests(activity_id);
CREATE INDEX segment_yearly_bests_recording ON segment_yearly_bests(recording_id);

-- Efforts own segment deletion cascades; per-activity facts must not lock definitions.
CREATE TABLE segment_split_efforts (
 effort_id uuid NOT NULL REFERENCES segment_efforts(id) ON DELETE CASCADE,
 split_count smallint NOT NULL CHECK (split_count IN (5,10,20)),
 user_pid uuid NOT NULL,
 segment_id uuid NOT NULL,
 activity_id uuid NOT NULL,
 recording_id uuid NOT NULL,
 started_at timestamptz,
 started_at_ns integer NOT NULL CHECK (started_at_ns BETWEEN 0 AND 999),
 duration_seconds double precision NOT NULL CHECK (duration_seconds > 0 AND duration_seconds < 'Infinity'),
 available_seconds double precision CHECK (available_seconds >= 0 AND available_seconds < 'Infinity'),
 PRIMARY KEY(effort_id,split_count)
);
CREATE INDEX segment_split_efforts_owner_segment ON segment_split_efforts(user_pid,segment_id,split_count);
CREATE INDEX segment_split_efforts_activity ON segment_split_efforts(activity_id);
CREATE INDEX segment_split_efforts_recording ON segment_split_efforts(recording_id);
CREATE TABLE segment_effort_splits (
 effort_id uuid NOT NULL,
 split_count smallint NOT NULL,
 section_no smallint NOT NULL CHECK (section_no > 0 AND section_no <= split_count),
 seconds double precision NOT NULL CHECK (seconds > 0 AND seconds < 'Infinity'),
 distance_m double precision NOT NULL CHECK (distance_m > 0 AND distance_m < 'Infinity'),
 average_speed_mps double precision NOT NULL CHECK (average_speed_mps > 0 AND average_speed_mps < 'Infinity'),
 available_seconds double precision CHECK (available_seconds >= 0 AND available_seconds < 'Infinity'),
 PRIMARY KEY(effort_id,split_count,section_no),
 FOREIGN KEY(effort_id,split_count) REFERENCES segment_split_efforts(effort_id,split_count) ON DELETE CASCADE
);
CREATE TABLE segment_split_summaries (
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 split_count smallint NOT NULL CHECK (split_count IN (5,10,20)),
 user_pid uuid NOT NULL,
 effort_count integer NOT NULL CHECK (effort_count >= 0),
 theoretical_seconds double precision CHECK (theoretical_seconds > 0 AND theoretical_seconds < 'Infinity'),
 reference_effort_id uuid,
 calculated_at timestamptz NOT NULL,
 PRIMARY KEY(segment_id,split_count),
 CHECK ((effort_count = 0) = (theoretical_seconds IS NULL)),
 CHECK ((effort_count = 0) = (reference_effort_id IS NULL))
);
CREATE TABLE segment_split_bests (
 segment_id uuid NOT NULL,
 split_count smallint NOT NULL,
 section_no smallint NOT NULL CHECK (section_no > 0 AND section_no <= split_count),
 position smallint NOT NULL CHECK (position BETWEEN 0 AND 2),
 user_pid uuid NOT NULL,
 effort_id uuid NOT NULL,
 activity_id uuid NOT NULL,
 recording_id uuid NOT NULL,
 seconds double precision NOT NULL CHECK (seconds > 0 AND seconds < 'Infinity'),
 average_speed_mps double precision NOT NULL,
 PRIMARY KEY(segment_id,split_count,section_no,position),
 FOREIGN KEY(effort_id,split_count,section_no) REFERENCES segment_effort_splits(effort_id,split_count,section_no) ON DELETE CASCADE,
 FOREIGN KEY(segment_id,split_count) REFERENCES segment_split_summaries(segment_id,split_count) ON DELETE CASCADE
);
CREATE INDEX segment_split_bests_activity ON segment_split_bests(activity_id);
CREATE INDEX segment_split_bests_recording ON segment_split_bests(recording_id);

CREATE TABLE segment_builder_sources (
 segment_id uuid PRIMARY KEY REFERENCES segments(id) ON DELETE CASCADE,
 activity_id uuid NOT NULL,
 recording_id uuid NOT NULL,
 recording_sha256 text NOT NULL,
 part_no integer NOT NULL CHECK(part_no>=0),
 first_sample integer NOT NULL CHECK(first_sample>=0),
 last_sample integer NOT NULL CHECK(last_sample>first_sample)
);
CREATE INDEX segment_builder_sources_activity ON segment_builder_sources(activity_id);
CREATE INDEX segment_builder_sources_recording ON segment_builder_sources(recording_id);

-- +goose Down
DROP TABLE segment_builder_sources;
DROP TABLE segment_split_bests,segment_effort_splits,segment_split_efforts,segment_split_summaries;
DROP TABLE segment_yearly_bests;
DROP TABLE
 activities,
 activity_achievement_highlights,
 activity_achievements,
 activity_chart_points,
 activity_loads,
 activity_map_images,
 activity_samples,
 activity_uploads,
 fitness_daily,
 fitness_state,
 heart_rate_profiles,
 heart_rate_zone_durations,
 heatmap_contributions,
 recording_climb_results,
 recording_climbs,
 recording_events,
 recording_heart_rate_zones,
 recording_laps,
 recording_sessions,
 recording_match_summaries,
 recording_route_displays,
 recording_views,
 recordings,
 route_parts,
 segment_awards,
 segment_effort_points,
 segment_effort_views,
 segment_efforts,
 segment_match_results,
 segment_points,
 segment_standings,
 segment_summaries,
 segments,
 strava_connections,
 strava_receipts,
 strava_user_authorizations,
 users;
