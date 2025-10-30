-- +migrate Up
-- +migrate StatementBegin

CREATE TABLE IF NOT EXISTS bioskop (
			id SERIAL PRIMARY KEY,
			nama VARCHAR(100) NOT NULL,
			lokasi VARCHAR(200) NOT NULL,
			rating FLOAT DEFAULT 0.0
		)

-- +migrate StatementEnd