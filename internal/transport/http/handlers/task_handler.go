package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type TaskHandler struct {
	usecase taskusecase.Usecase
}

func NewTaskHandler(usecase taskusecase.Usecase) *TaskHandler {
	return &TaskHandler{usecase: usecase}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := buildCreateInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(r.Context(), input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTaskDTO(created))
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	task, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskDTO(task))
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req updateTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := buildUpdateInput(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.usecase.Update(r.Context(), id, input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskDTO(updated))
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.Delete(r.Context(), id); err != nil {
		writeUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.usecase.List(r.Context())
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	response := make([]taskDTO, 0, len(tasks))
	for i := range tasks {
		response = append(response, newTaskDTO(&tasks[i]))
	}

	writeJSON(w, http.StatusOK, response)
}

func getIDFromRequest(r *http.Request) (int64, error) {
	rawID := mux.Vars(r)["id"]
	if rawID == "" {
		return 0, errors.New("missing task id")
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		return 0, errors.New("invalid task id")
	}

	if id <= 0 {
		return 0, errors.New("invalid task id")
	}

	return id, nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	return nil
}

func writeUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, taskusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{
		"error": err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}

func buildCreateInput(req createTaskRequest) (taskusecase.CreateInput, error) {
	input := taskusecase.CreateInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
	}

	if req.DueDate != nil {
		dueDate, err := parseDate(*req.DueDate)
		if err != nil {
			return taskusecase.CreateInput{}, err
		}

		input.DueDate = &dueDate
	}

	if req.Recurrence != nil {
		rule, err := buildRecurrenceRule(*req.Recurrence)
		if err != nil {
			return taskusecase.CreateInput{}, err
		}

		input.Recurrence = rule
	}

	return input, nil
}

func buildUpdateInput(req updateTaskRequest) (taskusecase.UpdateInput, error) {
	input := taskusecase.UpdateInput{
		Title:         req.Title,
		Description:   req.Description,
		Status:        req.Status,
		DueDateSet:    req.DueDate.Set,
		RecurrenceSet: req.Recurrence.Set,
	}

	if req.DueDate.Set && req.DueDate.Value != nil {
		dueDate, err := parseDate(*req.DueDate.Value)
		if err != nil {
			return taskusecase.UpdateInput{}, err
		}

		input.DueDate = &dueDate
	}

	if req.Recurrence.Set && req.Recurrence.Value != nil {
		rule, err := buildRecurrenceRule(*req.Recurrence.Value)
		if err != nil {
			return taskusecase.UpdateInput{}, err
		}

		input.Recurrence = rule
	}

	return input, nil
}

func buildRecurrenceRule(req recurrenceRequestDTO) (*taskdomain.RecurrenceRule, error) {
	startDate, err := parseDate(req.StartDate)
	if err != nil {
		return nil, err
	}

	specificDates := make([]time.Time, 0, len(req.SpecificDates))
	for _, value := range req.SpecificDates {
		date, err := parseDate(value)
		if err != nil {
			return nil, err
		}

		specificDates = append(specificDates, date)
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	return &taskdomain.RecurrenceRule{
		Type:          req.Type,
		StartDate:     startDate,
		IntervalDays:  req.IntervalDays,
		DayOfMonth:    req.DayOfMonth,
		SpecificDates: specificDates,
		OddEvenMode:   req.OddEvenMode,
		Enabled:       enabled,
	}, nil
}

func parseDate(raw string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return time.Time{}, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	return taskdomain.NormalizeDate(date), nil
}
