package projects

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultPublicIDBackfillBatchSize = 250

// BackfillPublicIDs assigns stable public references to projects created
// before public_id existed. It is safe to re-run: already populated rows are
// never changed, including when another instance processes the same batch.
func BackfillPublicIDs(ctx context.Context, pool *pgxpool.Pool, batchSize int) (int64, error) {
	if batchSize <= 0 {
		batchSize = defaultPublicIDBackfillBatchSize
	}

	var updated int64
	for {
		rows, err := pool.Query(ctx,
			`SELECT id FROM projects WHERE public_id IS NULL ORDER BY id LIMIT $1`, batchSize)
		if err != nil {
			return updated, fmt.Errorf("select projects without public ID: %w", err)
		}

		ids := make([]int64, 0, batchSize)
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return updated, fmt.Errorf("scan project without public ID: %w", err)
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return updated, fmt.Errorf("iterate projects without public ID: %w", err)
		}
		rows.Close()

		if len(ids) == 0 {
			return updated, nil
		}

		for _, id := range ids {
			assigned, err := assignPublicID(ctx, pool, id)
			if err != nil {
				return updated, err
			}
			if assigned {
				updated++
			}
		}
	}
}

func assignPublicID(ctx context.Context, pool *pgxpool.Pool, projectID int64) (bool, error) {
	for attempt := 0; attempt < publicIDCreationMaxRetries; attempt++ {
		publicID, err := newPublicID()
		if err != nil {
			return false, fmt.Errorf("generate public ID: %w", err)
		}
		tag, err := pool.Exec(ctx,
			`UPDATE projects SET public_id = $1 WHERE id = $2 AND public_id IS NULL`, publicID, projectID)
		if isPublicIDCollision(err) {
			continue
		}
		if err != nil {
			return false, fmt.Errorf("assign public ID to project %d: %w", projectID, err)
		}
		return tag.RowsAffected() == 1, nil
	}
	return false, fmt.Errorf("assign public ID to project %d: %w", projectID, errors.New("public ID collision retry limit reached"))
}
