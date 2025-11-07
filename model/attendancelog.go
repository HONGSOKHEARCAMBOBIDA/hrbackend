package models

type AttendanceLog struct {
	ID              int    `json:"id" gorm:"primarykey"`
	EmployeeShiftID int    `json:"employee_shift_id" gorm:"column:employee_shift_id"`
	CheckDate       string `json:"check_date" gorm:"column:check_date"`
	CheckIn         string `json:"check_in" gorm:"column:check_in"`
	CheckOut        string `json:"check_out" gorm:"column:check_out"`
	Islate          int    `json:"is_late" gorm:"column:is_late"`
	IsLeftEarly     int    `json:"is_left_early" gorm:"column:is_left_early"`
	BranchID        int    `json:"branch_id" gorm:"column:branch_id"`
	Status          int    `json:"status" gorm:"column:status"`
}

type AttendanceLogRequestCreate struct {
	EmployeeShiftID int     `json:"employee_shift_id"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
}
type AttendanceResponse struct {
	ID              int    `json:"id"`
	EmployeeShiftID int    `json:"employee_shift_id "`
	CheckDate       string `json:"check_date"`
	CheckIn         string `json:"check_in"`
	CheckOut        string `json:"check_out"`
	IsLate          int    `json:"is_late"`
	IsLeftEarly     int    `json:"is_left_early"`
	BranchID        int    `json:"branch_id"`
	BranchName      string `json:"branch_name"`
	Status          int    `json:"status"`
	Nameen          string `json:"name_en" gorm:"column:name_en"`
	NameKh          string `json:"name_kh" gorm:"column:name_kh"`
	RoleID          int    `json:"role_id"`
	RoleName        string `json:"role_name"`
	Type            int    `json:"type" gorm:"column:type"`
	ShiftID         int    `json:"shift_id"`
	ShiftName       string `json:"shift_name"`
	StartTime       string `json:"start_time"`
	EndTime         string `json:"end_time"`
}
