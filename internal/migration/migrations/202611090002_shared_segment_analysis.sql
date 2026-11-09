-- +goose Up
-- Preserve existing publications while allowing independent results for each rider.
ALTER TABLE segment_summaries ADD COLUMN id uuid;
UPDATE segment_summaries SET id=segment_id;
ALTER TABLE segment_summaries ALTER COLUMN id SET NOT NULL;
ALTER TABLE segment_summaries DROP CONSTRAINT segment_summaries_pkey;
ALTER TABLE segment_summaries ADD PRIMARY KEY(id);
ALTER TABLE segment_summaries ADD CONSTRAINT segment_summaries_segment_user UNIQUE(segment_id,user_pid);

ALTER TABLE segment_yearly_bests DROP CONSTRAINT segment_yearly_bests_pkey;
ALTER TABLE segment_yearly_bests ADD PRIMARY KEY(segment_id,user_pid,year);

ALTER TABLE segment_split_bests DROP CONSTRAINT segment_split_bests_segment_id_split_count_fkey;
ALTER TABLE segment_split_bests DROP CONSTRAINT segment_split_bests_pkey;
ALTER TABLE segment_split_summaries DROP CONSTRAINT segment_split_summaries_pkey;
ALTER TABLE segment_split_summaries ADD PRIMARY KEY(segment_id,user_pid,split_count);
ALTER TABLE segment_split_bests ADD PRIMARY KEY(segment_id,user_pid,split_count,section_no,position);
ALTER TABLE segment_split_bests ADD FOREIGN KEY(segment_id,user_pid,split_count)
 REFERENCES segment_split_summaries(segment_id,user_pid,split_count) ON DELETE CASCADE;
CREATE INDEX segments_catalog_order ON segments(created_at DESC,id DESC);

-- +goose Down
-- PostgreSQL refuses rollback if multiple riders now have publications for one segment.
-- Never discard another rider's saved results to restore the old keys.
DROP INDEX segments_catalog_order;
ALTER TABLE segment_split_bests DROP CONSTRAINT segment_split_bests_segment_id_user_pid_split_count_fkey;
ALTER TABLE segment_split_bests DROP CONSTRAINT segment_split_bests_pkey;
ALTER TABLE segment_split_summaries DROP CONSTRAINT segment_split_summaries_pkey;
ALTER TABLE segment_split_summaries ADD PRIMARY KEY(segment_id,split_count);
ALTER TABLE segment_split_bests ADD PRIMARY KEY(segment_id,split_count,section_no,position);
ALTER TABLE segment_split_bests ADD FOREIGN KEY(segment_id,split_count)
 REFERENCES segment_split_summaries(segment_id,split_count) ON DELETE CASCADE;
ALTER TABLE segment_yearly_bests DROP CONSTRAINT segment_yearly_bests_pkey;
ALTER TABLE segment_yearly_bests ADD PRIMARY KEY(segment_id,year);
ALTER TABLE segment_summaries DROP CONSTRAINT segment_summaries_segment_user;
ALTER TABLE segment_summaries DROP CONSTRAINT segment_summaries_pkey;
ALTER TABLE segment_summaries ADD PRIMARY KEY(segment_id);
ALTER TABLE segment_summaries DROP COLUMN id;
