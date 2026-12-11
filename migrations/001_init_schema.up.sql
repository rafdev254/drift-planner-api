CREATE TABLE IF NOT EXISTS tasks (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(180) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    type VARCHAR(20) NOT NULL CHECK (type IN ('daily', 'weekly', 'monthly', 'quarterly', 'one_time')),
    category VARCHAR(30) NOT NULL CHECK (category IN ('Health', 'Learning', 'Works', 'Home', 'Games')),
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'pending', 'done', 'dropped')),
    source VARCHAR(20) NOT NULL DEFAULT 'manual' CHECK (source IN ('planned', 'randomized', 'manual')),
    scheduled_date DATE NULL,
    due_date DATE NULL,
    is_recurring BOOLEAN NOT NULL DEFAULT FALSE,
    weight INT NOT NULL DEFAULT 1 CHECK (weight >= 1 AND weight <= 10),
    cooldown_days INT NOT NULL DEFAULT 1 CHECK (cooldown_days >= 0),
    is_randomizable BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    completed_at TIMESTAMPTZ NULL,
    dropped_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_date ON tasks (scheduled_date);
CREATE INDEX IF NOT EXISTS idx_tasks_status_type ON tasks (status, type);
CREATE INDEX IF NOT EXISTS idx_tasks_category ON tasks (category);
CREATE INDEX IF NOT EXISTS idx_tasks_randomizer ON tasks (is_active, is_randomizable, status);

CREATE TABLE IF NOT EXISTS task_executions (
    id BIGSERIAL PRIMARY KEY,
    task_id BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    execution_date DATE NOT NULL,
    period_type VARCHAR(20) NOT NULL CHECK (period_type IN ('daily', 'weekly', 'monthly', 'quarterly')),
    period_start DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'pending', 'done', 'dropped')),
    source VARCHAR(20) NOT NULL DEFAULT 'planned' CHECK (source IN ('planned', 'randomized', 'manual')),
    completed_at TIMESTAMPTZ NULL,
    dropped_at TIMESTAMPTZ NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (task_id, execution_date)
);

CREATE INDEX IF NOT EXISTS idx_exec_date_status ON task_executions (execution_date, status);
CREATE INDEX IF NOT EXISTS idx_exec_period ON task_executions (period_type, period_start, status);

CREATE TABLE IF NOT EXISTS randomizer_logs (
    id BIGSERIAL PRIMARY KEY,
    target_date DATE NOT NULL,
    reroll_count INT NOT NULL DEFAULT 0,
    max_reroll INT NOT NULL DEFAULT 3,
    selected_task_ids BIGINT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_randomizer_target_date ON randomizer_logs (target_date);
