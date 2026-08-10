package postgres

import (
	"github.com/cutimgboy/travel-china/backend/internal/content/postgres/dbgen"
	"github.com/jackc/pgx/v5/pgtype"
)

var _ pgtype.Text = dbgen.FindPOICandidatesParams{}.NormalizedPhone
