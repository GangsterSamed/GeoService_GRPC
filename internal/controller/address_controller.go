package controller

import (
	"encoding/json"
	"net/http"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/client"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
)

// AddressController отвечает за обработку запросов, связанных с адресами
type AddressController struct {
	responder Responder
	geoClient client.GeoClient
}

// NewAddressController создаёт новый экземпляр контроллера
func NewAddressController(responder Responder, geoClient client.GeoClient) *AddressController {
	return &AddressController{
		responder: responder,
		geoClient: geoClient,
	}
}

// AddressSearchHandler обрабатывает запрос на поиск адресов
//
// @Summary Поиск адреса
// @Description Возвращает список адресов по строке запроса, используя внешний геосервис
// @Tags Геоданные
// @Accept json
// @Produce json
// @Param input body models.RequestAddressSearch true "Параметры поиска"
// @Example {json} Пример запроса:
//
//	{
//	    "query": "Москва, Ленина 1"
//	}
//
// @Success 200 {object} models.ResponseAddress "Успешный ответ"
// @Failure 400 {object} models.ErrorResponse "Невалидный запрос"
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router /api/address/search [post]
func (ac *AddressController) AddressSearchHandler(w http.ResponseWriter, r *http.Request) {
	var req models.RequestAddressSearch
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ac.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Вызываем бизнес-логику
	addresses, err := ac.geoClient.AddressSearch(req.Query)
	if err != nil {
		ac.responder.RespondError(w, http.StatusInternalServerError, "Service unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	ac.responder.RespondJSON(w, http.StatusOK, models.ResponseAddress{Addresses: addresses})
}

// AddressGeocodeHandler выполняет поиск адреса по геоданным
//
// @Summary Обратное геокодирование
// @Description Возвращает адреса по географическим координатам (широта/долгота)
// @Tags Геоданные
// @Accept json
// @Produce json
// @Param input body models.RequestAddressGeocode true "Координаты для поиска"
// @Example {json} Пример запроса:
//
//	{
//	    "lat": "55.7558",
//	    "lng": "37.6173"
//	}
//
// @Success 200 {object} models.ResponseAddress "Успешный ответ"
// @Failure 400 {object} models.ErrorResponse "Невалидные координаты"
// @Failure 500 {object} models.ErrorResponse "Ошибка сервера"
// @Router /api/address/geocode [post]
func (ac *AddressController) AddressGeocodeHandler(w http.ResponseWriter, r *http.Request) {
	var req models.RequestAddressGeocode
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ac.responder.RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	addresses, err := ac.geoClient.GeoCode(req.Lat, req.Lng)
	if err != nil {
		ac.responder.RespondError(w, http.StatusInternalServerError, "Service unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	ac.responder.RespondJSON(w, http.StatusOK, models.ResponseAddress{Addresses: addresses})
}
