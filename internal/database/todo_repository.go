package database

import (
	"log"
	"time"
	"todo-replication/internal/domain"

	"github.com/upper/db/v4"
)

const TodosTableName = "todos"

type todo struct {
	ID          uint64     `db:"id"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	Status      string     `db:"status"`
	Deadline    *time.Time `db:"deadline"`
	CreatedDate time.Time  `db:"created_date"`
	UpdatedDate time.Time  `db:"updated_date"`
}

type TodoRepository interface {
	Save(t domain.Todo) (domain.Todo, error)
	FindList(from, to time.Time) ([]domain.Todo, error)
	Find(id uint64) (domain.Todo, error)
	Update(t domain.Todo) (domain.Todo, error)
	UpdateStatus(id uint64, status string) (domain.Todo, error)
	Delete(id uint64) error
}

type todoRepository struct {
	coll db.Collection
	sess db.Session
}

func NewTodoRepository(sess db.Session) TodoRepository {
	return todoRepository{
		coll: sess.Collection(TodosTableName),
		sess: sess,
	}
}

func (r todoRepository) Save(t domain.Todo) (domain.Todo, error) {
	td := r.domainToModel(t)
	td.CreatedDate = time.Now()
	td.UpdatedDate = time.Now()
	td.Status = "NEW"

	row, err := r.sess.SQL().QueryRow("INSERT INTO todos (title, description, status, deadline, created_date, updated_date) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		td.Title, td.Description, td.Status, td.Deadline, td.CreatedDate, td.UpdatedDate)
	if err != nil {
		log.Printf("Save error: %s", err)
		return domain.Todo{}, err
	}

	err = row.Scan(&td.ID)
	if err != nil {
		log.Printf("Save scan error: %s", err)
		return domain.Todo{}, err
	}

	return r.modelToDomain(td), nil
}

func (r todoRepository) FindList(from, to time.Time) ([]domain.Todo, error) {
	var todos []todo

	err := r.coll.
		Find(db.Cond{
			"created_date >=": from,
			"created_date <=": to,
		}).
		OrderBy("deadline", "created_date").
		All(&todos)
	if err != nil {
		return nil, err
	}

	var result []domain.Todo
	for _, t := range todos {
		result = append(result, r.modelToDomain(t))
	}
	return result, nil
}

func (r todoRepository) Find(id uint64) (domain.Todo, error) {
	var td todo
	row, err := r.sess.SQL().QueryRow("SELECT id, title, description, status, deadline, created_date, updated_date FROM todos WHERE id = $1", id)
	if err != nil {
		return domain.Todo{}, err
	}

	err = row.Scan(&td.ID, &td.Title, &td.Description, &td.Status, &td.Deadline, &td.CreatedDate, &td.UpdatedDate)
	if err != nil {
		return domain.Todo{}, err
	}

	return r.modelToDomain(td), nil
}

func (r todoRepository) Update(t domain.Todo) (domain.Todo, error) {
	_, err := r.sess.SQL().Update("todos").
		Set("title", t.Title).
		Set("description", t.Description).
		Set("deadline", t.Deadline).
		Set("updated_date", time.Now()).
		Where("id = ?", t.ID).
		Exec()
	if err != nil {
		return domain.Todo{}, err
	}

	var td todo
	row, err := r.sess.SQL().QueryRow("SELECT id, title, description, status, deadline, created_date, updated_date FROM todos WHERE id = $1", t.ID)
	if err != nil {
		return domain.Todo{}, err
	}

	err = row.Scan(&td.ID, &td.Title, &td.Description, &td.Status, &td.Deadline, &td.CreatedDate, &td.UpdatedDate)
	if err != nil {
		return domain.Todo{}, err
	}

	return r.modelToDomain(td), nil
}

func (r todoRepository) UpdateStatus(id uint64, status string) (domain.Todo, error) {
	q := r.sess.SQL().Update("todos").
		Set("status", status).
		Set("updated_date", time.Now()).
		Where("id = ?", id)

	_, err := q.Exec()
	if err != nil {
		log.Printf("UpdateStatus error: %s", err)
		return domain.Todo{}, err
	}

	var td todo
	err = r.coll.Find(db.Cond{"id =": id}).Select("*").One(&td)
	if err != nil {
		return domain.Todo{}, err
	}

	return r.modelToDomain(td), nil
}

func (r todoRepository) Delete(id uint64) error {
	return r.coll.Find(db.Cond{"id": id}).Delete()
}

func (r todoRepository) domainToModel(t domain.Todo) todo {
	return todo{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Deadline:    t.Deadline,
		CreatedDate: t.CreatedDate,
		UpdatedDate: t.UpdatedDate,
	}
}

func (r todoRepository) modelToDomain(t todo) domain.Todo {
	return domain.Todo{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Deadline:    t.Deadline,
		CreatedDate: t.CreatedDate,
		UpdatedDate: t.UpdatedDate,
	}
}
