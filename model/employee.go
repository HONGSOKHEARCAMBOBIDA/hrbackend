package models

type Employee struct {
	ID               uint   `gorm:"primarykey" json:"id"`
	BranchID         int    `json:"branch_id"`
	NameEn           string `json:"name_en"`
	NameKh           string `json:"name_kh"`
	Gender           int    `json:"gender"`
	Dob              string `json:"dob"`
	Contact          string `json:"contact"`
	NationalIDNumber string `json:"national_id_number"`
	VillageID        int    `json:"village_id"`
	RoleID           int    `json:"role_id"`
	HireDate         string `json:"hire_date"`
	Type             int    `json:"type"`
}
type EmployeeResponse struct {
	Id               int    `json:"id" gorm:"primarykey"`
	BranchID         int    `json:"branch_id"`
	BranchName       string `json:"branch_name"`
	NameEn           string `json:"name_en"`
	NameKh           string `json:"name_kh"`
	Gender           int    `json:"gender"`
	Dob              string `json:"dob"`
	Contact          string `json:"contact"`
	NationalIDNumber string `json:"national_id_number"`
	ProvinceId       int    `json:"province_id"`
	ProvinceName     string `json:"province_name"`
	DistrictID       int    `json:"district_id"`
	DistrictName     string `json:"district_name"`
	CommuneId        int    `json:"commune_id"`
	CommuneName      string `json:"commune_name"`
	VillageID        int    `json:"village_id"`
	VillageName      string `json:"village_name"`
	RoleID           int    `json:"role_id"`
	RoleName         string `json:"role_name"`
	HireDate         string `json:"hire_date"`
	Type             int    `json:"type"`
	ShiftId          int    `json:"shift_id"`
	ShiftName        string `json:"shift_name"`
	StartTime        string `json:"start_time"`
	EndTime          string `json:"end_time"`
	EmployeeShiftID  int    `json:"employee_shitf_id"`
	SalaryID         int    `json:"salary_id"`
	BaseSalary       string `json:"base_salary" gorm:"column:base_salary"`
	WordDay          int    `json:"worked_day" gorm:"column:worked_day"`
	DailyRate        string `json:"daily_rate" gorm:"column:daily_rate"`
	IsActive         bool   `json:"is_active"`
	AssignBranch     int    `json:"assign_branch_id" gorm:"column:assign_branch_id"`
}
type EmployeeRequestUpdate struct {
	BranchID         int    `json:"branch_id"`
	NameEn           string `json:"name_en"`
	NameKh           string `json:"name_kh"`
	Gender           int    `json:"gender"`
	Dob              string `json:"dob"`
	Contact          string `json:"contact"`
	NationalIDNumber string `json:"national_id_number"`
	VillageID        int    `json:"village_id"`
	RoleID           int    `json:"role_id"`
	HireDate         string `json:"hire_date"`
	Type             int    `json:"type"`
}
