CREATE TABLE IF NOT EXISTS product_station_routes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_product_id INTEGER NOT NULL,
    station_id INTEGER,
    printer_device_id INTEGER,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_product_station_routes_product ON product_station_routes(product_product_id);
CREATE INDEX IF NOT EXISTS idx_product_station_routes_station ON product_station_routes(station_id);
CREATE INDEX IF NOT EXISTS idx_product_station_routes_printer ON product_station_routes(printer_device_id);

CREATE TABLE IF NOT EXISTS printer_devices (
    id INTEGER PRIMARY KEY,
    station_id INTEGER,
    name TEXT NOT NULL DEFAULT '',
    ip TEXT NOT NULL,
    port INTEGER NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 1,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_printer_devices_station ON printer_devices(station_id);

CREATE TABLE IF NOT EXISTS print_jobs (
    print_ref TEXT PRIMARY KEY,
    payload_hash TEXT NOT NULL,
    status TEXT NOT NULL,
    response_json TEXT,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
