package data

import (
	"context"
	"fmt"
	"time"
)

type StructureRow struct {
	ID          int64     `json:"id"`
	OperatorID  int64     `json:"operator_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	CorridorID  int64     `json:"corridor_id"`
	Lat         float64   `json:"lat"`
	Lng         float64   `json:"lng"`
	FacingDeg   int16     `json:"facing_deg"`
	Format      string    `json:"format"`
	WidthM      float64   `json:"width_m"`
	HeightM     float64   `json:"height_m"`
	Illuminated bool      `json:"illuminated"`
	ListRateKES int32     `json:"list_rate_kes"`
	State       string    `json:"state"`
	Notes       *string   `json:"notes,omitempty"`
	Version     int32     `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (m Models) ListStructures(ctx context.Context, operatorID int64, q string, corridorID int64, f Filters) ([]StructureRow, Metadata, error) {
	query := fmt.Sprintf(`
		SELECT COUNT(*) OVER(), id, operator_id, code, name, corridor_id, lat::float8, lng::float8,
		       facing_deg, format::text, width_m::float8, height_m::float8, illuminated,
		       list_rate_kes, state::text, notes, version, created_at, updated_at
		FROM structures
		WHERE operator_id = $1
		  AND ($2 = '' OR search @@ plainto_tsquery('english', $2))
		  AND ($3 = 0 OR corridor_id = $3)
		ORDER BY %s %s, id ASC
		LIMIT $4 OFFSET $5`, f.SortColumn(), f.SortDirection())

	rows, err := m.DB.Query(ctx, query, operatorID, q, corridorID, f.Limit(), f.Offset())
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	out := []StructureRow{}
	for rows.Next() {
		var s StructureRow
		if err := rows.Scan(
			&totalRecords, &s.ID, &s.OperatorID, &s.Code, &s.Name, &s.CorridorID,
			&s.Lat, &s.Lng, &s.FacingDeg, &s.Format, &s.WidthM, &s.HeightM,
			&s.Illuminated, &s.ListRateKES, &s.State, &s.Notes, &s.Version,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, Metadata{}, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}
	return out, CalculateMetadata(totalRecords, f.Page, f.PageSize), nil
}
