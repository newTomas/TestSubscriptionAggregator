CREATE TABLE subscriptions (
	id UUID PRIMARY KEY,
	service_name VARCHAR(64) NOT NULL,
	price int NOT NULL DEFAULT 0,
	user_id UUID NOT NULL,
	start_date DATE NOT NULL,
	end_date DATE
);

CREATE INDEX idx_user_id_service_name ON subscriptions (user_id, service_name);
