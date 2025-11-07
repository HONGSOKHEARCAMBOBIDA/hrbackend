package models

type Payroll struct {
	ID                            int     `json:"id"`
	SalaryID                      int     `json:"salary_id" gorm:"column:salary_id"`
	PayrollYear                   int     `json:"payroll_year" gorm:"column:payroll_year"`
	PayrollMonth                  int     `json:"payrollmonth" gorm:"column:payrollmonth"`
	GrossSalary                   float64 `json:"grosssalary" gorm:"column:grosssalary"`
	TotalLate                     int     `json:"total_late" gorm:"column:total_late"`
	LatePenalty                   int     `json:"latepenalty" gorm:"column:latepenalty"`
	ToalEarlyexit                 int     `json:"total_earlyexit" gorm:"column:total_earlyexit"`
	TotalExitpenalty              int     `json:"totalexitpenalty" gorm:"column:totalexitpenalty"`
	LeaveWithPermission           int     `json:"leave_with_permission" gorm:"column:leave_with_permission"`
	PeanaltyLeaveWithPermission   float64 `json:"penalty_leave_with_permission" gorm:"column:penalty_leave_with_permission"`
	LeaveWithoutPermission        int     `json:"leave_without_permission" gorm:"column:leave_without_permission"`
	PenaltyLeaveWithoutPermission float64 `json:"penalty_leave_without_permission" gorm:"column:penalty_leave_without_permission"`
	LeaveWeekend                  int     `json:"leave_weekend" gorm:"column:leave_weekend"`
	PenaltyLeaveWeekend           float64 `json:"penalty_leave_weekend" gorm:"column:penalty_leave_weekend"`
	LoanDeduction                 float64 `json:"loanDeduction" gorm:"column:loanDeduction"`
	IsAttendanceBonus             int     `json:"is_attendance_bonus" gorm:"column:is_attendance_bonus"`
	BonusType                     string  `json:"bonus_type" gorm:"column:bonus_type"`
	BonusAmount                   float64 `json:"bonus_amount" gorm:"column:bonus_amount"`
	TotalDeduction                float64 `json:"totalDeductions" gorm:"column:totalDeductions"`
	NetSalary                     float64 `json:"netsalary" gorm:"column:netsalary"`
	Status                        int     `json:"status" gorm:"column:status"`
	BranchId                      int     `json:"branch_id" gorm:"column:branch_id"`
}

type PayrollRequestCreate struct {
	SalaryID                      int     `json:"salary_id" gorm:"column:salary_id"`
	PayrollMonth                  int     `json:"payrollmonth" gorm:"column:payrollmonth"`
	GrossSalary                   float64 `json:"notdeduction" gorm:"column:notdeduction"`
	TotalLate                     int     `json:"total_late" gorm:"column:total_late"`
	LatePenalty                   int     `json:"penaltylate" gorm:"column:penaltylate"`
	ToalEarlyexit                 int     `json:"total_earlyexit" gorm:"column:total_earlyexit"`
	TotalExitpenalty              int     `json:"totalexitpenalty" gorm:"column:totalexitpenalty"`
	LeaveWithPermission           int     `json:"leave_with_permission" gorm:"column:leave_with_permission"`
	PeanaltyLeaveWithPermission   float64 `json:"penalty_leave_with_permission" gorm:"column:penalty_leave_with_permission"`
	LeaveWithoutPermission        int     `json:"leave_without_permission" gorm:"column:leave_without_permission"`
	PenaltyLeaveWithoutPermission float64 `json:"penalty_leave_without_permission" gorm:"column:penalty_leave_without_permission"`
	LeaveWeekend                  int     `json:"leave_weekend" gorm:"column:leave_weekend"`
	PenaltyLeaveWeekend           float64 `json:"penalty_leave_weekend" gorm:"column:penalty_leave_weekend"`
	LoanID                        int     `json:"loan_id"`
	LoanDeduction                 float64 `json:"loanDeduction" gorm:"column:loanDeduction"`
	IsAttendanceBonus             int     `json:"is_attendance_bonus" gorm:"column:is_attendance_bonus"`
	BonusType                     string  `json:"bonus_type" gorm:"column:bonus_type"`
	BonusAmount                   float64 `json:"bonus_amount" gorm:"column:bonus_amount"`
	TotalDeduction                float64 `json:"totalDeductions" gorm:"column:totalDeductions"`
	NetSalary                     float64 `json:"netsalary" gorm:"column:netsalary"`
	Status                        int     `json:"status" gorm:"column:status"`
	BranchId                      int     `json:"branch_id" gorm:"column:branch_id"`
}
type PayResponse struct {
	ID                            int     `json:"id"`
	SalaryID                      int     `json:"salary_id"`
	EmployeeShiftID               int     `json:"employee_shift_id"`
	BaseSalary                    float64 `json:"base_salary"`
	WorkDay                       int     `json:"worked_day"`
	DailyRate                     float64 `json:"daily_rate"`
	EmployeeID                    int     `json:"employee_id"`
	NameEn                        string  `json:"name_en"`
	NameKh                        string  `json:"name_kh"`
	Gender                        int     `json:"gender"`
	RoleID                        int     `json:"role_id"`
	RoleName                      string  `json:"role_name"`
	ShiftID                       int     `json:"shift_id"`
	ShiftName                     string  `json:"shift_name"`
	StartTime                     string  `json:"start_time"`
	EndTime                       string  `json:"end_time"`
	Payrollyear                   int     `json:"payroll_year"`
	PayrollMonth                  int     `json:"payrollmonth"`
	GrossSalary                   float64 `json:"grosssalary"`
	TotalLate                     int     `json:"total_late"`
	LatePenalty                   int     `json:"latepenalty"`
	TotalEarlyExit                int     `json:"total_earlyexit"`
	TotalEarlyPenaltyExit         int     `json:"totalexitpenalty"`
	LeaveWithPermission           int     `json:"leave_with_permission"`
	PeanaltyLeaveWithPermission   int     `json:"penalty_leave_with_permission"`
	LeaveWithoutPermission        int     `json:"leave_without_permission"`
	PenaltyLeaveWithoutPermission float64 `json:"penalty_leave_without_permission"`
	LeaveWeekend                  int     `json:"leave_weekend"`
	PenaltyLeaveWeekend           int     `json:"penalty_leave_weekend"`
	LoanDeduction                 float64 `json:"loanDeduction"`
	IsAttendanceBonus             int     `json:"is_attendance_bonus"`
	BonusType                     string  `json:"bonus_type"`
	BonusAmount                   int     `json:"bonus_amount"`
	TotalDeduction                float64 `json:"totalDeductions"`
	NetSalary                     float64 `json:"netsalary"`
	Status                        int     `json:"status"`
	BranchID                      int     `json:"branch_id"`
	BranchName                    string  `json:"branch_name"`
}
