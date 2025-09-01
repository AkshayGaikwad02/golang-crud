package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/akshaygaikwad/students-api/internal/storage"
	"github.com/akshaygaikwad/students-api/internal/types"
	"github.com/akshaygaikwad/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Creating a new student")

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			slog.Error("Request body is empty")
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("request body is empty")))
			return
		}

		if err != nil {
			slog.Error("Error decoding request body", slog.Any("error", err))
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation
		if err := validator.New().Struct(student); err != nil {
			slog.Error("Validation error while creating student", slog.Any("error", err))
			validatorErrs := err.(validator.ValidationErrors)
			response.WriteJSON(w, http.StatusBadRequest, response.ValidationError(validatorErrs))
			return
		}

		lastId, err := storage.CreateStudent(student.Name, student.Email, student.Age)
		if err != nil {
			slog.Error("Error creating student", slog.String("name", student.Name), slog.String("email", student.Email))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("Student created successfully", slog.Int64("student_id", lastId))

		response.WriteJSON(w, http.StatusCreated, map[string]string{"message": "Student created successfully", "student_id": strconv.FormatInt(lastId, 10)})
	}
}

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("student ID is required")))
			return
		}
		slog.Info("Getting a student by ID", slog.String("id", id))
		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			slog.Error("Error parsing student ID", slog.String("id", id))
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("invalid student ID")))
			return
		}
		student, err := storage.GetStudentById(intId)
		if err != nil {
			slog.Error("Error getting student by ID", slog.String("id", id))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		response.WriteJSON(w, http.StatusOK, student)
	}
}

func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Getting student list")
		students, err := storage.GetStudentList()
		if err != nil {
			slog.Error("Error getting student list", slog.Any("error", err))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		response.WriteJSON(w, http.StatusOK, students)
	}
}

func UpdateStudent(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Updating a student")
		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			slog.Error("Request body is empty")
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("request body is empty")))
			return
		}
		if err != nil {
			slog.Error("Error decoding request body", slog.Any("error", err))
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		// request validation
		if err := validator.New().Struct(student); err != nil {
			slog.Error("Validation error while updating student", slog.Any("error", err))
			validatorErrs := err.(validator.ValidationErrors)
			response.WriteJSON(w, http.StatusBadRequest, response.ValidationError(validatorErrs))
			return
		}
		err = storage.UpdateStudent(student.ID, student.Name, student.Email, student.Age)
		if err != nil {
			slog.Error("Error updating student", slog.Int64("id", student.ID))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		slog.Info("Student updated successfully", slog.Int64("student_id", student.ID))
		response.WriteJSON(w, http.StatusOK, map[string]string{"message": "Student updated successfully"})
	}
}

func DeleteStudent(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("student ID is required")))
			return
		}
		slog.Info("Deleting a student by ID", slog.String("id", id))
		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			slog.Error("Error parsing student ID", slog.String("id", id))
			response.WriteJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("invalid student ID")))
			return
		}
		err = storage.DeleteStudent(intId)
		if err != nil {
			slog.Error("Error deleting student by ID", slog.String("id", id))
			response.WriteJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		slog.Info("Student deleted successfully", slog.Int64("student_id", intId))
		response.WriteJSON(w, http.StatusOK, map[string]string{"message": "Student deleted successfully"})
	}
}
