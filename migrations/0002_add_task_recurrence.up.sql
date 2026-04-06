ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS due_date DATE,
	ADD COLUMN IF NOT EXISTS source_task_id BIGINT REFERENCES tasks(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_tasks_due_date ON tasks (due_date);
CREATE INDEX IF NOT EXISTS idx_tasks_source_task_id ON tasks (source_task_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_tasks_source_due_date ON tasks (source_task_id, due_date) WHERE source_task_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS task_recurrence_rules (
	task_id BIGINT PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
	type TEXT NOT NULL,
	start_date DATE NOT NULL,
	interval_days INTEGER NULL,
	day_of_month INTEGER NULL,
	specific_dates JSONB NULL,
	odd_even_mode TEXT NULL,
	enabled BOOLEAN NOT NULL DEFAULT TRUE,
	CONSTRAINT chk_task_recurrence_type CHECK (type IN ('daily', 'monthly', 'specific_dates', 'odd_even')),
	CONSTRAINT chk_task_recurrence_interval_days CHECK (interval_days IS NULL OR interval_days >= 1),
	CONSTRAINT chk_task_recurrence_day_of_month CHECK (day_of_month IS NULL OR day_of_month BETWEEN 1 AND 30),
	CONSTRAINT chk_task_recurrence_odd_even_mode CHECK (odd_even_mode IS NULL OR odd_even_mode IN ('odd', 'even'))
);

CREATE INDEX IF NOT EXISTS idx_task_recurrence_rules_enabled ON task_recurrence_rules (enabled);
