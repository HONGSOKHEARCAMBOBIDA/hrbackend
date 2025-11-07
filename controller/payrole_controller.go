package controller

import (
	"HRbackend/config"
	"HRbackend/constant/share"
	"HRbackend/helper"
	models "HRbackend/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func CreatePayroll(c *gin.Context) {
	var inputs []models.PayrollRequestCreate
	userid, ok := helper.GetUserID(c)
	if !ok {
		share.RespondError(c, http.StatusUnauthorized, "login please")
	}

	// Bind array of JSON objects
	if err := c.ShouldBindJSON(&inputs); err != nil {
		share.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if len(inputs) == 0 {
		share.RespondError(c, http.StatusBadRequest, "គ្មានប្រាក់ខែផ្ដល់")
		return
	}

	currentYear := time.Now().Year()

	for _, input := range inputs {
		// Step 1: Create payroll record
		p := models.Payroll{
			SalaryID:                      input.SalaryID,
			PayrollYear:                   currentYear,
			PayrollMonth:                  input.PayrollMonth,
			GrossSalary:                   input.GrossSalary,
			TotalLate:                     input.TotalLate,
			LatePenalty:                   input.LatePenalty,
			ToalEarlyexit:                 input.ToalEarlyexit,
			TotalExitpenalty:              input.TotalExitpenalty,
			LeaveWithPermission:           input.LeaveWithPermission,
			PeanaltyLeaveWithPermission:   input.PeanaltyLeaveWithPermission,
			LeaveWithoutPermission:        input.LeaveWithoutPermission,
			PenaltyLeaveWithoutPermission: input.PenaltyLeaveWithoutPermission,
			LeaveWeekend:                  input.LeaveWeekend,
			PenaltyLeaveWeekend:           input.PenaltyLeaveWeekend,
			LoanDeduction:                 input.LoanDeduction,
			IsAttendanceBonus:             input.IsAttendanceBonus,
			BonusType:                     input.BonusType,
			BonusAmount:                   input.BonusAmount,
			TotalDeduction:                input.TotalDeduction,
			NetSalary:                     input.NetSalary,
			Status:                        1,
			BranchId:                      input.BranchId,
		}

		if err := config.DB.Create(&p).Error; err != nil {
			share.RespondError(c, http.StatusInternalServerError, "មិនអាចបង្កើតប្រាក់ខែបានទេ")
			return
		}

		// Step 2: Update loan and insert receive record if loan exists
		if input.LoanID != 0 && input.LoanDeduction > 0 {
			var loan models.Loan
			if err := config.DB.First(&loan, input.LoanID).Error; err == nil {
				newRemaining := loan.RemainingAmount - float64(input.LoanDeduction)
				if newRemaining < 0 {
					newRemaining = 0
				}
				loan.RemainingAmount = newRemaining

				if err := config.DB.Save(&loan).Error; err != nil {
					share.RespondError(c, http.StatusInternalServerError, "មិនអាចធ្វើបច្ចុប្បន្នភាពប្រាក់កម្ចីបានទេ")
					return
				}

				// Step 3: Create receive record
				newReceive := models.Recieve{
					LoanID:       input.LoanID,
					BranchID:     input.BranchId,
					RecieveDate:  time.Now(),
					TotalRecieve: float64(input.LoanDeduction),
					PayrollID:    p.ID,
					RecieveByID:  userid, // now we have payroll ID
				}

				if err := config.DB.Create(&newReceive).Error; err != nil {
					share.RespondError(c, http.StatusInternalServerError, "មិនអាចរក្សាទុកទិន្នន័យទទួលប្រាក់បានទេ")
					return
				}
			}
		}
	}

	share.ResponeSuccess(c, 200, "Payroll Created Successfully")
}
