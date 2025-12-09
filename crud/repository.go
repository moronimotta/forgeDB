package crud

import "github.com/moronimotta/forgeDB/db"

type Repo struct {
	CRUDBase
	db db.Database
}

func NewRepo(db db.Database) *Repo {
	return &Repo{
		db: db,
	}
}

func (r *Repo) Create(entity interface{}) error {
	if err := r.db.GetDB().Create(entity).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repo) Get(entity interface{}, id interface{}) error {
	if err := r.db.GetDB().First(entity, id).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repo) GetAll(entities interface{}) error {
	if err := r.db.GetDB().Find(entities).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repo) Update(entity interface{}) error {
	if err := r.db.GetDB().Save(entity).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repo) Delete(entity interface{}, id interface{}) error {
	if err := r.db.GetDB().Delete(entity, id).Error; err != nil {
		return err
	}
	return nil
}
