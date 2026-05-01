package repository

import (
	"database/sql"

	"github.com/google/uuid"
)

type DocumentRepository struct {
	DB *sql.DB
}

func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{
		DB: db,
	}
}

func (r *DocumentRepository) CreateDocument(title, language, content string) (string, error) {
	docID := uuid.New().String()
	versionID := uuid.New().String()

	tx, err := r.DB.Begin()
	if err != nil {
		return "", err
	}

	_, err = tx.Exec(`
		INSERT INTO documents(id, title, language)
		VALUES($1, $2, $3)
	`, docID, title, language)

	if err != nil {
		tx.Rollback()
		return "", err
	}

	_, err = tx.Exec(`
		INSERT INTO document_versions (id, document_id, content, version)
		VALUES ($1, $2, $3, 1)
	`, versionID, docID, content)

	if err != nil {
		tx.Rollback()
		return "", err
	}

	return docID, tx.Commit()

}

func (r *DocumentRepository) GetDocument(docID string) (string, string, string, error) {
	var title, language, content string

	err := r.DB.QueryRow(`
		SELECT d.title, d.language, dv.content
		FROM documents d
		JOIN document_versions dv ON d.id = dv.document_id
		WHERE d.id = $1
		ORDER BY dv.version DESC
		LIMIT 1
	`, docID).Scan(&title, &language, &content)

	return title, language, content, err
}

func (r *DocumentRepository) UpdateDocument(docID, content string) error {
	var version int

	err := r.DB.QueryRow(`
		SELECT COALESCE(MAX(version), 0)
		FROM document_versions
		WHERE document_id = $1
	`, docID).Scan(&version)

	if err != nil {
		return err
	}

	newVersion := version + 1

	_, err = r.DB.Exec(`
		INSERT INTO document_versions (id, document_id, content, version)
		VALUES ($1, $2, $3, $4)
	`, uuid.New().String(), docID, content, newVersion)

	return err
}
