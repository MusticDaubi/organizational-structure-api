-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id INTEGER REFERENCES departments(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_name_per_parent UNIQUE (name, parent_id)
    );

CREATE UNIQUE INDEX idx_departments_unique_name_root ON departments (name) WHERE parent_id IS NULL;
CREATE UNIQUE INDEX idx_departments_unique_name_child ON departments (name, parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX idx_departments_parent_id ON departments(parent_id);

CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    department_id INTEGER NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    full_name VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    hired_at DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
    );

CREATE INDEX idx_employees_department_id ON employees(department_id);
CREATE INDEX idx_employees_created_at ON employees(created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_employees_created_at;
DROP INDEX IF EXISTS idx_employees_department_id;
DROP INDEX IF EXISTS idx_departments_unique_name_child;
DROP INDEX IF EXISTS idx_departments_unique_name_root;
DROP INDEX IF EXISTS idx_departments_parent_id;

DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;

-- +goose StatementEnd