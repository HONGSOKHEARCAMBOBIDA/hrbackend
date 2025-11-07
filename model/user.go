package models

type User struct {
	ID               uint    `json:"id"`
	BranchID         int     `json:"branch_id"`
	NameEn           string  `json:"name_en"`
	NameKh           string  `json:"name_kh"`
	UserName         string  `json:"username" gorm:"column:username"`
	Email            string  `json:"email"`
	Password         string  `json:"password"`
	Gender           int     `json:"gender"`
	Dob              string  `json:"dob"`
	Contact          string  `json:"contact"`
	NationalIDNumber string  `json:"national_id_number"`
	VillageID        int     `json:"village_id"`
	RoleID           int     `json:"role_id"`
	EmployeeID       int     `json:"employee_id"`
	Branch           Branch  `gorm:"foreignKey:BranchID"`
	Role             Role    `gorm:"foreignKey:RoleID"`
	Village          Village `gorm:"foreignKey:VillageID"`
}

type LoginReq struct {
	Contact  string `json:"contact"`
	Password string `json:"password"`
}
type UserReqInsert struct {
	BranchID         int     `json:"branch_id"`
	NameEn           string  `json:"name_en"`
	NameKh           string  `json:"name_kh"`
	UserName         string  `json:"username"`
	Email            string  `json:"email" binding:"required,email"`
	Password         string  `json:"password"`
	Gender           int     `json:"gender"`
	Dob              string  `json:"dob"`
	Contact          string  `json:"contact"`
	NationalIDNumber string  `json:"national_id_number"`
	VillageID        int     `json:"village_id"`
	RoleID           int     `json:"role_id"`
	EmployeeID       int     `json:"employee_id"`
	HireDate         string  `json:"hire_date"`
	Type             int     `json:"type"`
	ShiftID          int     `json:"shift_id"`
	BaseSalary       float64 `json:"base_salary"`
	WorkedDay        int     `json:"worked_day"`
	EffectTiveDate   string  `json:"effective_date"`
}
type UserReqUpdate struct {
	BranchID         int    `json:"branch_id" binding:"required"`
	NameEn           string `json:"name_en"`
	NameKh           string `json:"name_kh"`
	UserName         string `json:"user_name"`
	Email            string `json:"email" binding:"required,email"`
	Gender           int    `json:"gender"`
	Dob              string `json:"dob"`
	Contact          string `json:"contact"`
	NationalIDNumber string `json:"national_id_number"`
	VillageID        int    `json:"village_id"`
	RoleID           int    `json:"role_id"`
}
type UserResponse struct {
	Id               int    `json:"id" gorm:"primarykey"`
	BranchID         int    `json:"branch_id"`
	BranchName       string `json:"branch_name"`
	NameEn           string `json:"name_en"`
	NameKh           string `json:"name_kh"`
	UserName         string `json:"username" gorm:"column:username"`
	Email            string `json:"email"`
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
	IsActive         bool   `json:"is_active"`
}
type UserResponseV2 struct {
	ID      int     `json:"id"`
	NameKh  string  `json:"name_kh"`
	Branch  Branch  `json:"branch"`
	Role    Role    `json:"role"`
	Village Village `json:"village"`
}
