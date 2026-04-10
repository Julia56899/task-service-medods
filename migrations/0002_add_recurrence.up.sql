CREATE TABLE task_recurrence_settings (
    id             BIGSERIAL PRIMARY KEY,
    type           TEXT NOT NULL,
    interval       INT,
    day_of_month   INT,
    specific_dates DATE[],
    parity         TEXT,
    start_date     DATE,
    end_date       DATE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE tasks
    ADD COLUMN recurrence_id  BIGINT REFERENCES task_recurrence_settings(id),
    ADD COLUMN scheduled_date DATE;

CREATE INDEX IF NOT EXISTS idx_tasks_recurrence_id ON tasks (recurrence_id);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_date ON tasks (scheduled_date);
