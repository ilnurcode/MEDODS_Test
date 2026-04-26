CREATE TABLE IF NOT EXISTS recurrence_rules (
	group_id TEXT PRIMARY KEY,
	type TEXT NOT NULL CHECK (type IN ('daily', 'monthly', 'specific_dates', 'month_parity')),
	start_date DATE NULL,
	end_date DATE NULL,
	interval_days INTEGER NULL CHECK (interval_days IS NULL OR interval_days >= 1),
	day_of_month INTEGER NULL CHECK (day_of_month IS NULL OR day_of_month BETWEEN 1 AND 30),
	parity TEXT NULL CHECK (parity IS NULL OR parity IN ('even', 'odd')),
	specific_dates JSONB NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS scheduled_date DATE NULL,
	ADD COLUMN IF NOT EXISTS recurrence_group_id TEXT NULL;

DO $$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_constraint
		WHERE conname = 'fk_tasks_recurrence_group'
	) THEN
		ALTER TABLE tasks
			ADD CONSTRAINT fk_tasks_recurrence_group
			FOREIGN KEY (recurrence_group_id)
			REFERENCES recurrence_rules (group_id)
			ON DELETE SET NULL;
	END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_date ON tasks (scheduled_date);
CREATE INDEX IF NOT EXISTS idx_tasks_recurrence_group_id ON tasks (recurrence_group_id);
