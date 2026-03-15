package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"local_printer/internal/model"
)

type PrintJob struct {
	PrintRef    string
	PayloadHash string
	Status      string
	Response    *model.LocalPrintResponse
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepository) ApplyMigrations(ctx context.Context, migrationFile string) error {
	content, err := os.ReadFile(migrationFile)
	if err != nil {
		return fmt.Errorf("read migration file: %w", err)
	}
	queries := strings.Split(string(content), ";")
	for _, q := range queries {
		stmt := strings.TrimSpace(q)
		if stmt == "" {
			continue
		}
		if _, err := r.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("execute migration: %w", err)
		}
	}
	return nil
}

func (r *SQLiteRepository) UpsertProductStationRoutes(ctx context.Context, routes []model.ProductStationRoute) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM product_station_routes`); err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO product_station_routes (product_product_id, station_id, printer_device_id, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, route := range routes {
		if _, err := stmt.ExecContext(ctx, route.ProductProductID, route.StationID, route.PrinterDeviceID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *SQLiteRepository) UpsertPrinterDevices(ctx context.Context, printers []model.PrinterDevice) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM printer_devices`); err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO printer_devices (id, station_id, name, ip, port, is_active, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, printer := range printers {
		active := 0
		if printer.IsActive {
			active = 1
		}
		if _, err := stmt.ExecContext(ctx, printer.ID, printer.StationID, printer.Name, printer.IP, printer.Port, active); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *SQLiteRepository) GetProductStationRoutes(ctx context.Context) ([]model.ProductStationRoute, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT product_product_id, station_id, printer_device_id
		FROM product_station_routes
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []model.ProductStationRoute
	for rows.Next() {
		var route model.ProductStationRoute
		if err := rows.Scan(&route.ProductProductID, &route.StationID, &route.PrinterDeviceID); err != nil {
			return nil, err
		}
		routes = append(routes, route)
	}
	return routes, rows.Err()
}

func (r *SQLiteRepository) GetPrinterDevices(ctx context.Context) ([]model.PrinterDevice, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, station_id, name, ip, port, is_active
		FROM printer_devices
		WHERE is_active = 1
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var printers []model.PrinterDevice
	for rows.Next() {
		var printer model.PrinterDevice
		var isActive int
		if err := rows.Scan(&printer.ID, &printer.StationID, &printer.Name, &printer.IP, &printer.Port, &isActive); err != nil {
			return nil, err
		}
		printer.IsActive = isActive == 1
		printers = append(printers, printer)
	}
	return printers, rows.Err()
}

func (r *SQLiteRepository) GetPrintJob(ctx context.Context, printRef string) (*PrintJob, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT print_ref, payload_hash, status, response_json, created_at, updated_at
		FROM print_jobs
		WHERE print_ref = ?
	`, printRef)

	var job PrintJob
	var responseJSON sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&job.PrintRef, &job.PayloadHash, &job.Status, &responseJSON, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if responseJSON.Valid && responseJSON.String != "" {
		var resp model.LocalPrintResponse
		if err := json.Unmarshal([]byte(responseJSON.String), &resp); err == nil {
			job.Response = &resp
		}
	}
	job.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	job.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
	return &job, nil
}

func (r *SQLiteRepository) UpsertPrintJob(ctx context.Context, printRef, payloadHash, status string, response *model.LocalPrintResponse) error {
	var responseJSON string
	if response != nil {
		encoded, err := json.Marshal(response)
		if err != nil {
			return err
		}
		responseJSON = string(encoded)
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO print_jobs (print_ref, payload_hash, status, response_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT(print_ref) DO UPDATE SET
			payload_hash = excluded.payload_hash,
			status = excluded.status,
			response_json = excluded.response_json,
			updated_at = CURRENT_TIMESTAMP
	`, printRef, payloadHash, status, responseJSON)
	return err
}
