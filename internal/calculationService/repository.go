package calculationService

import "gorm.io/gorm"

// ОСНОВНЫЕ МЕТОДЫ CRUD

type CalculationRepository interface {
	CreateCalculation(calc Calculation) error
	GetAllCalculation() ([]Calculation, error)
	GetCalculationByID(id string) (Calculation, error)
	UpdateCalculationByID(calc Calculation) error
	DelCalculation(id string) error
}

type calcRepository struct {
	db *gorm.DB
}

func NewCalculationRepository(db *gorm.DB) CalculationRepository {
	return &calcRepository{db: db}
}

func (r *calcRepository) CreateCalculation(calc Calculation) error {
	return r.db.Create(&calc).Error
}

func (r *calcRepository) GetAllCalculation() ([]Calculation, error) {
	var calculations []Calculation
	err := r.db.Find(&calculations).Error
	return calculations, err
}

func (r *calcRepository) GetCalculationByID(id string) (Calculation, error) {
	var calc Calculation
	err := r.db.First(&calc, "id = ?", id).Error
	return calc, err
}

func (r *calcRepository) UpdateCalculationByID(calc Calculation) error {
	return r.db.Save(&calc).Error
}

func (r *calcRepository) DelCalculation(id string) error {
	return r.db.Where("id = ?", id).Delete(&Calculation{}).Error
}
