package controller

import (
	"encoding/json"
	"github.com/go-chi/chi"
	"net/http"
	"strconv"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/service"
)

type UserController struct {
	responder Responder
	service   service.UserServiceImpl
}

func NewUserController(r Responder, s service.UserServiceImpl) *UserController {
	return &UserController{responder: r, service: s}
}

// @Summary Создание нового пользователя
// @Description Создает нового пользователя в БД
// @Accept json
// @Produce json
// @Param user body models.User true "User data"
// @Success 201 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router /api/users [post]
func (uc *UserController) Create(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		uc.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err := uc.service.CreateUser(user)
	if err != nil {
		uc.responder.RespondError(w, http.StatusInternalServerError, "Service unavailable")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	uc.responder.RespondJSON(w, http.StatusCreated, models.UserResponse{ID: user.ID})
}

// @Summary Получение пользователя по id
// @Description Получает пользователя по id
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.User
// @Failure 404  {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/users/{id} [get]
func (uc *UserController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	user, err := uc.service.GetUserByID(id)
	if err != nil {
		uc.responder.RespondError(w, http.StatusNotFound, "User not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	uc.responder.RespondJSON(w, http.StatusOK, user)
}

// @Summary Обновление пользователя
// @Description Обновляет пользователя по id
// @Accept json
// @Produce json
// @Param user body models.User true "Updated user"
// @Success 200 {object} models.User
// @Failure 400 {object} models.ErrorResponse "Неверный запрос"
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router  /api/users [put]
func (uc *UserController) Update(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		uc.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err := uc.service.UpdateUser(user)
	if err != nil {
		uc.responder.RespondError(w, http.StatusInternalServerError, "Service unavailable")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	uc.responder.RespondJSON(w, http.StatusOK, user)
}

// @Summary Удаление пользователя
// @Description Удаляет пользователя по id
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.UserResponse
// @Failure  404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/users/{id} [delete]
func (uc *UserController) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := uc.service.DeleteUser(id)
	if err != nil {
		uc.responder.RespondError(w, http.StatusNotFound, "User not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	uc.responder.RespondJSON(w, http.StatusOK, models.UserResponse{ID: id})
}

// @Summary Получение списка пользователей
// @Description Получает список пользователей
// @Accept json
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {object} models.User
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router /api/users [get]
func (uc *UserController) List(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	result, err := uc.service.ListUsers(limit, offset)
	if err != nil {
		uc.responder.RespondError(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	response := struct {
		Users      []models.User `json:"users"`
		TotalCount int           `json:"total_count"`
	}{
		Users:      result.Users,
		TotalCount: result.TotalCount,
	}

	w.Header().Set("Content-Type", "application/json")
	uc.responder.RespondJSON(w, http.StatusOK, response)
}
