package store

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/dao/model"
)

type Store struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *Store { return &Store{DB: db} }

func (s *Store) Migrate() error {
	return s.DB.AutoMigrate(
		&model.User{},
		&model.Container{},
		&model.Submission{},
		&model.Setting{},
	)
}

// ---------- User ----------

func (s *Store) CreateUser(u *model.User) error {
	return s.DB.Create(u).Error
}

func (s *Store) FindUserByUsername(username string) (*model.User, error) {
	var u model.User
	err := s.DB.Where("username = ?", username).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &u, err
}

func (s *Store) FindUserByID(id int64) (*model.User, error) {
	var u model.User
	err := s.DB.First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &u, err
}

func (s *Store) UpdatePasscode(userID int64, hash string) error {
	return s.DB.Model(&model.User{}).Where("id = ?", userID).Update("passcode_hash", hash).Error
}

// ---------- Container ----------

func (s *Store) CreateContainer(c *model.Container) error {
	return s.DB.Create(c).Error
}

func (s *Store) FindContainerByUserTier(userID int64, tier string) (*model.Container, error) {
	var c model.Container
	err := s.DB.Where("user_id = ? AND tier = ?", userID, tier).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) FindContainerByTokenHash(hash string) (*model.Container, error) {
	var c model.Container
	err := s.DB.Where("token_hash = ?", hash).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) FindContainerByID(id int64) (*model.Container, error) {
	var c model.Container
	err := s.DB.First(&c, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) FindContainerByName(name string) (*model.Container, error) {
	var c model.Container
	err := s.DB.Where("docker_name = ?", name).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) SaveContainer(c *model.Container) error {
	return s.DB.Save(c).Error
}

func (s *Store) UpdateContainerFields(id int64, fields map[string]any) error {
	return s.DB.Model(&model.Container{}).Where("id = ?", id).Updates(fields).Error
}

func (s *Store) CountActive() (int64, error) {
	var n int64
	err := s.DB.Model(&model.Container{}).
		Where("status IN ?", []string{model.ContainerCreating, model.ContainerRunning, model.ContainerResetting}).
		Count(&n).Error
	return n, err
}

func (s *Store) CountActiveByTier(tier string) (int64, error) {
	var n int64
	err := s.DB.Model(&model.Container{}).
		Where("tier = ? AND status IN ?", tier, []string{model.ContainerCreating, model.ContainerRunning, model.ContainerResetting}).
		Count(&n).Error
	return n, err
}

func (s *Store) ListContainers() ([]model.Container, error) {
	var out []model.Container
	err := s.DB.Order("id ASC").Find(&out).Error
	return out, err
}

func (s *Store) ListContainersByUser(userID int64) ([]model.Container, error) {
	var out []model.Container
	err := s.DB.Where("user_id = ?", userID).Order("id ASC").Find(&out).Error
	return out, err
}

// ---------- Submission ----------

func (s *Store) FindSubmission(userID, questionID int64) (*model.Submission, error) {
	var sub model.Submission
	err := s.DB.Where("user_id = ? AND question_id = ?", userID, questionID).First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sub, err
}

func (s *Store) CreateSubmission(sub *model.Submission) error {
	return s.DB.Create(sub).Error
}

func (s *Store) ListSubmissionsByUser(userID int64) ([]model.Submission, error) {
	var out []model.Submission
	err := s.DB.Where("user_id = ?", userID).Order("created_at ASC").Find(&out).Error
	return out, err
}

func (s *Store) ListAllSubmissions() ([]model.Submission, error) {
	var out []model.Submission
	err := s.DB.Order("created_at ASC").Find(&out).Error
	return out, err
}

func (s *Store) ListUsers() ([]model.User, error) {
	var out []model.User
	err := s.DB.Order("id ASC").Find(&out).Error
	return out, err
}

// ---------- Setting ----------

func (s *Store) AllSettings() (map[string]string, error) {
	var rows []model.Setting
	if err := s.DB.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.K] = r.V
	}
	return out, nil
}

func (s *Store) SetSetting(k, v string) error {
	row := model.Setting{K: k, V: v, UpdatedAt: time.Now()}
	return s.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "k"}},
		DoUpdates: clause.AssignmentColumns([]string{"v", "updated_at"}),
	}).Create(&row).Error
}

func (s *Store) SetSettings(kv map[string]string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for k, v := range kv {
			row := model.Setting{K: k, V: v, UpdatedAt: time.Now()}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "k"}},
				DoUpdates: clause.AssignmentColumns([]string{"v", "updated_at"}),
			}).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
