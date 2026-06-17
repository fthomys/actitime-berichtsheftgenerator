package actitime

type errorEnvelope struct {
	Key string `json:"key"`
}

type usersResponse struct {
	Key   string `json:"key"`
	Items []struct {
		ID           int    `json:"id"`
		FirstName    string `json:"firstName"`
		LastName     string `json:"lastName"`
		DepartmentID int    `json:"departmentId"`
	} `json:"items"`
	Departments map[string]struct {
		Name string `json:"name"`
	} `json:"departments"`
}

type User struct {
	ID         int
	FullName   string
	Department string
}

type timetrackResponse struct {
	Data []TimetrackDay `json:"data"`
}

type TimetrackDay struct {
	Date    string   `json:"date"`
	Records []Record `json:"records"`
}

type Record struct {
	Time    int     `json:"time"`
	Comment *string `json:"comment"`
}

type leavetimeResponse struct {
	Data       []LeavetimeEntry `json:"data"`
	LeaveTypes map[string]struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"leaveTypes"`
}

type LeavetimeEntry struct {
	Date        string `json:"date"`
	LeaveTime   int    `json:"leaveTime"`
	LeaveTypeID int    `json:"leaveTypeId"`
}

type Leavetime struct {
	Entries []LeavetimeEntry
	Types   map[int]string
}

type scheduleResponse struct {
	Schedule []int `json:"schedule"`
}
