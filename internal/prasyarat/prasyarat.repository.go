package prasyarat

import (
	"context"
	"database/sql"
)

type NilaiMahasiswa struct {
	KodeMK     string
	NilaiHuruf string
	Bobot      float64
	Lulus      bool
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetAllPrasyarat(ctx context.Context) ([]Prasaratan, error) {
	query := `SELECT id, kode_mk, kode_mk_syarat, nilai_minimal FROM prasyarat_node ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Prasaratan{}
	for rows.Next() {
		var n Prasaratan
		var kodeSyarat, nilaiMin sql.NullString
		if err := rows.Scan(&n.ID, &n.KodeMK, &kodeSyarat, &nilaiMin); err != nil {
			return nil, err
		}
		if kodeSyarat.Valid {
			n.KodeMKSyarat = &kodeSyarat.String
		}
		if nilaiMin.Valid {
			n.NilaiMinimal = &nilaiMin.String
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *Repository) GetPrasyaratByKodeMK(ctx context.Context, kodeMK string) ([]Prasaratan, error) {
	query := `SELECT id, kode_mk, kode_mk_syarat, nilai_minimal FROM prasyarat_node WHERE kode_mk = ? ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, query, kodeMK)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Prasaratan{}
	for rows.Next() {
		var n Prasaratan
		var kodeSyarat, nilaiMin sql.NullString
		if err := rows.Scan(&n.ID, &n.KodeMK, &kodeSyarat, &nilaiMin); err != nil {
			return nil, err
		}
		if kodeSyarat.Valid {
			n.KodeMKSyarat = &kodeSyarat.String
		}
		if nilaiMin.Valid {
			n.NilaiMinimal = &nilaiMin.String
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *Repository) CekPrasyaratAda(ctx context.Context, kodeMK, kodeMKSyarat string) (bool, error) {
	query := `SELECT COUNT(*) FROM prasyarat_node WHERE kode_mk = ? AND kode_mk_syarat = ?`
	var count int
	if err := r.db.QueryRowContext(ctx, query, kodeMK, kodeMKSyarat).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) CreatePrasaratan(ctx context.Context, n Prasaratan) (int, error) {
	query := `INSERT INTO prasyarat_node (kode_mk, kode_mk_syarat, nilai_minimal) VALUES (?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, n.KodeMK, n.KodeMKSyarat, n.NilaiMinimal)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (r *Repository) DeleteByKodeMK(ctx context.Context, kodeMK string) error {
	query := `DELETE FROM prasyarat_node WHERE kode_mk = ?`
	_, err := r.db.ExecContext(ctx, query, kodeMK)
	return err
}

func (r *Repository) GetSkalaNilai(ctx context.Context) (map[string]float64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT nilai_huruf, bobot FROM skala_nilai`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skala := make(map[string]float64)
	for rows.Next() {
		var huruf string
		var bobot float64
		if err := rows.Scan(&huruf, &bobot); err != nil {
			return nil, err
		}
		skala[huruf] = bobot
	}
	return skala, rows.Err()
}

func (r *Repository) GetRiwayatNilai(ctx context.Context, nim string) (map[string]NilaiMahasiswa, error) {
	query := `SELECT kode_mk, nilai_huruf, bobot, lulus FROM riwayat_nilai WHERE nim = ?`
	rows, err := r.db.QueryContext(ctx, query, nim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hasil := make(map[string]NilaiMahasiswa)
	for rows.Next() {
		var nm NilaiMahasiswa
		if err := rows.Scan(&nm.KodeMK, &nm.NilaiHuruf, &nm.Bobot, &nm.Lulus); err != nil {
			return nil, err
		}
		if existing, ok := hasil[nm.KodeMK]; !ok || nm.Bobot > existing.Bobot {
			hasil[nm.KodeMK] = nm
		}
	}
	return hasil, rows.Err()
}
