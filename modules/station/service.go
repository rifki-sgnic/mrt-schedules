package station

import (
	"encoding/json"
	"errors"
	"mrt-schedules/common/client"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Service interface {
	GetAllStations() (response []StationResponse, err error)
	CheckScheduleByStation(id string) (response []ScheduleResponse, err error)
}

type service struct {
	client *http.Client
}

func NewService() Service {
	return &service{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *service) GetAllStations() (response []StationResponse, err error) {
	// layer service
	url := "https://beweb-dev.jakartamrt.co.id/middleware/api/datum"

	byteResponse, err := client.DoRequest(s.client, url)

	if err != nil {
		return
	}

	var stations StationData
	err = json.Unmarshal(byteResponse, &stations)

	for _, item := range stations.Data {
		response = append(response, StationResponse{
			Id:   strconv.Itoa(item.Id),
			Name: item.Name,
			Slug: item.Slug,
		})
	}

	return
}

func (s *service) CheckScheduleByStation(id string) (response []ScheduleResponse, err error) {
	// layer service
	url := "https://beweb-dev.jakartamrt.co.id/middleware/api/datum"

	byteResponse, err := client.DoRequest(s.client, url)

	if err != nil {
		return
	}

	var schedule ScheduleData
	err = json.Unmarshal(byteResponse, &schedule)

	var selectedSchedule Schedule
	var found bool
	for _, item := range schedule.Data {
		if strconv.Itoa(item.StationId) == id {
			selectedSchedule = item
			found = true
			break
		}
	}

	if !found {
		err = errors.New("Station not found")
		return
	}

	response, err = ConvertDataToResponses(selectedSchedule)
	if err != nil {
		return
	}

	return
}

func ConvertDataToResponses(schedule Schedule) (response []ScheduleResponse, err error) {
	var (
		LineLBB = "Stasiun Lebak Bulus Bank Syariah Indonesia"
		LineBHI = "Stasiun Bundaran HI Bank Jakarta"
	)

	scheduleLBB := schedule.Object.Schedule.WeekdaysStart
	scheduleBHI := schedule.Object.Schedule.WeekdaysEnd

	scheduleLBBParsed, err := ConvertScheduleToTimeFormat(scheduleLBB)
	if err != nil {
		return
	}

	scheduleBHIParsed, err := ConvertScheduleToTimeFormat(scheduleBHI)
	if err != nil {
		return
	}

	for _, item := range scheduleLBBParsed {
		if item.Format("15:04:05") > time.Now().Format("15:04:05") {
			response = append(response, ScheduleResponse{
				StationId:    strconv.Itoa(schedule.StationId),
				StationName:  LineLBB,
				ScheduleTime: item.Format("15:04:05"),
			})
		}
	}

	for _, item := range scheduleBHIParsed {
		if item.Format("15:04:05") > time.Now().Format("15:04:05") {
			response = append(response, ScheduleResponse{
				StationId:    strconv.Itoa(schedule.StationId),
				StationName:  LineBHI,
				ScheduleTime: item.Format("15:04:05"),
			})
		}
	}

	return
}

func ConvertScheduleToTimeFormat(schedule string) (response []time.Time, err error) {
	var (
		parsedTime time.Time
		schedules  = strings.Split(schedule, ";")
	)

	for _, item := range schedules {
		trimmedTime := strings.TrimSpace(item)
		if trimmedTime == "" {
			continue
		}

		parsedTime, err = time.Parse("15:04:05", trimmedTime)
		if err != nil {
			err = errors.New("Invalid time format: " + trimmedTime)
			return
		}

		response = append(response, parsedTime)
	}

	return
}
