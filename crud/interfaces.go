package crud

type CRUDBase interface {
	Create(entity interface{}) error
	Get(entity interface{}, id interface{}) error
	GetAll(entities interface{}) error
	Update(entity interface{}) error
	Delete(entity interface{}, id interface{}) error
}
