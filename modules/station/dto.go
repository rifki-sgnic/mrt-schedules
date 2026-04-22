package station

type Station struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type StationData struct {
	Data []Station `json:"data"`
}

type StationResponse struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Schedule struct {
	StationId   int    `json:"id"`
	StationName string `json:"name"`
	Object      struct {
		Schedule struct {
			WeekdaysStart string `json:"weekdaysStart"`
			WeekdaysEnd   string `json:"weekdaysEnd"`
		} `json:"schedule"`
	} `json:"object"`
}

type ScheduleData struct {
	Data []Schedule `json:"data"`
}

type ScheduleResponse struct {
	StationId    string `json:"id"`
	StationName  string `json:"name"`
	ScheduleTime string `json:"time"`
}
