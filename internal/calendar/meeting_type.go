package calendar

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

/*
Правила полей типа встречи — из спецификации; форма владельца повторяет их до отправки,
но сервер проверяет поля независимо от фронтенда. Ограничений длины нет: защиту от чрезмерных
тел даёт только лимит размера запроса.
*/
const (
	/*
		maxIDLength — предел длины идентификатора. Идентификатор попадает в адрес страницы встречи
		(/booking?type=<id>) и в путь API (/api/event-types/{id}/slots), поэтому кроме длины
		запрещены пробелы и разделители URL.
	*/
	maxIDLength = 64
)

// maxCreateMeetingTypeBody ограничивает тело запроса — единственная защита от чрезмерных названий и описаний.
const maxCreateMeetingTypeBody = 64 << 10

// meetingTypeIDPattern допускает латинские буквы, цифры, дефис и подчёркивание; первый символ — буква или цифра.
var meetingTypeIDPattern = regexp.MustCompile(fmt.Sprintf(`^[A-Za-z0-9][A-Za-z0-9_-]{0,%d}$`, maxIDLength-1))

// createMeetingTypeRequest — тело POST /api/event-types. Поля-указатели отличают отсутствующее поле от нулевого значения.
type createMeetingTypeRequest struct {
	ID              *string
	Title           *string
	Description     *string
	DurationMinutes *int32
}

/*
decodeCreateMeetingTypeRequest разбирает тело строго по контракту: не JSON, неизвестное
или отсутствующее поле, дробная длительность или длительность вне int32 дают errBodyOutsideContract.
*/
func decodeCreateMeetingTypeRequest(w http.ResponseWriter, r *http.Request) (createMeetingTypeRequest, error) {
	var request createMeetingTypeRequest
	if err := decodeStrict(w, r, maxCreateMeetingTypeBody, map[string]any{
		"id":              &request.ID,
		"title":           &request.Title,
		"description":     &request.Description,
		"durationMinutes": &request.DurationMinutes,
	}); err != nil {
		return request, err
	}
	if request.ID == nil || request.Title == nil || request.Description == nil || request.DurationMinutes == nil {
		return request, errBodyOutsideContract
	}
	return request, nil
}

/*
validate проверяет поля запроса и возвращает тип встречи с обрезанными краевыми пробелами
вместе с ошибками — по одной на каждое неверное поле, в порядке контракта.
*/
func (request createMeetingTypeRequest) validate() (MeetingType, []fieldError) {
	meetingType := MeetingType{
		ID:              *request.ID,
		Title:           strings.TrimSpace(*request.Title),
		Description:     strings.TrimSpace(*request.Description),
		DurationMinutes: int(*request.DurationMinutes),
	}
	var fieldErrors []fieldError

	if !meetingTypeIDPattern.MatchString(meetingType.ID) {
		fieldErrors = append(fieldErrors, fieldError{"id", fmt.Sprintf(
			"Идентификатор — от 1 до %d символов: латинские буквы, цифры, дефис и подчёркивание; первый символ — буква или цифра", maxIDLength)})
	}
	if meetingType.Title == "" {
		fieldErrors = append(fieldErrors, fieldError{"title", "Название обязательно"})
	}
	if meetingType.Description == "" {
		fieldErrors = append(fieldErrors, fieldError{"description", "Описание обязательно"})
	}
	if meetingType.DurationMinutes <= 0 {
		fieldErrors = append(fieldErrors, fieldError{"durationMinutes", "Длительность должна быть целым положительным числом минут"})
	}

	return meetingType, fieldErrors
}
