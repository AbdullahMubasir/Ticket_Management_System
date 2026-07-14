package services

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ticket-management-system/models"
)

var (
	ErrTicketNotFound = errors.New("ticket not found")
)

type TicketService struct{}

func NewTicketService() *TicketService {
	return &TicketService{}
}

func uniqueEmails(emails []string) []string {

	seen := make(map[string]bool)

	var result []string

	for _, email := range emails {

		email = strings.ToLower(strings.TrimSpace(email))

		if email == "" {
			continue
		}

		if !seen[email] {

			seen[email] = true

			result = append(result, email)
		}
	}

	return result
}

func (s *TicketService) getCompanyEmailsForUser(db *sql.DB, companyName string,
) ([]string, error) {

	var companyMail sql.NullString

	err := db.QueryRow(`
        SELECT TOP 1 company_mail
        FROM UserMaster
        WHERE company_name = @p1
          AND company_mail IS NOT NULL
          AND LTRIM(RTRIM(company_mail)) <> ''
    `, companyName).Scan(&companyMail)

	if err != nil {
		return nil, err
	}

	var emails []string

	if companyMail.Valid {

		mailList :=
			strings.ReplaceAll(
				companyMail.String,
				";",
				",",
			)

		for _, email := range strings.Split(mailList, ",") {

			email = strings.TrimSpace(email)

			if email != "" {
				emails = append(emails, email)
			}
		}
	}

	return uniqueEmails(emails), nil
}

// CreateTicket creates a new ticket
func (s *TicketService) CreateTicket(
	db *sql.DB,
	ticket *models.TicketCreate,
	createdBy int,
) (*models.Ticket, error) {

	var (
		ticketID int
		traceID  string
	)

	// =====================================
	// CREATE TICKET
	// =====================================

	err := db.QueryRow(`

		EXEC sp_CreateTicket
    @title = @p1,
    @company_name = @p2,
    @customer_name = @p3,
    @employee_name = @p4,
    @project_name = @p5,
    @project_id = @p6,
    @assigned_to = @p7,
    @ticket_type = @p8,
    @priority = @p9,
    @description = @p10,
    @due_date = @p11,
    @so_number = @p12,
    @remarks = @p13,
    @invoice = @p14,
    @created_by = @p15
			`,

		ticket.Title,

		ticket.CompanyName,

		ticket.CustomerName,

		ticket.EmployeeName,

		ticket.ProjectName,

		ticket.ProjectID,

		ticket.AssignedTo,

		ticket.TicketType,

		ticket.Priority,

		ticket.Description,

		ticket.DueDate,

		ticket.SoNumber,

		ticket.Remarks,

		ticket.Invoice,

		createdBy,
	).Scan(
		&ticketID,
		&traceID,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to create ticket: %w",
				err,
			)
	}

	s.AddTicketHistory(

		db,

		ticketID,

		"Ticket Created",

		"",

		"",

		"",

		nil,

		createdBy,
	)

	// =====================================
	// AUTO GET COMPANY NAME
	// FOR NORMAL USERS
	// =====================================

	if ticket.CompanyName == nil {

		var userCompany sql.NullString
		var companyMail sql.NullString

		err = db.QueryRow(`

			SELECT company_name, company_mail

			FROM UserMaster

			WHERE user_id = @p1

		`,
			createdBy,
		).Scan(
			&userCompany,
			&companyMail,
		)

		if err == nil && userCompany.Valid {

			ticket.CompanyName =
				&userCompany.String
		}
	}

	// =====================================
	// GET CREATOR EMAIL
	// =====================================

	var creatorEmail string

	err = db.QueryRow(`

		SELECT email

		FROM UserMaster

		WHERE user_id = @p1

	`,
		createdBy,
	).Scan(
		&creatorEmail,
	)

	if err != nil {

		fmt.Println(
			"FAILED TO GET USER EMAIL:",
			err,
		)

	} else {

		// =================================
		// DESCRIPTION
		// =================================

		description := ""

		if ticket.Description != nil {

			description =
				*ticket.Description
		}

		// =================================
		// SEND EMAIL ASYNC
		// =================================

		emailService :=
			NewEmailService()

		companyEmails, companyErr := s.getCompanyEmailsForUser(db, *ticket.CompanyName)

		if companyErr != nil {
			fmt.Println(
				"FAILED TO GET COMPANY EMAILS:",
				companyErr,
			)
		}

		go func() {

			err :=
				emailService.SendTicketCreatedEmail(

					creatorEmail,

					companyEmails,

					ticketID,

					ticket.Title,

					description,
				)

			if err != nil {

				fmt.Println(
					"EMAIL SEND ERROR:",
					err,
				)
			}

		}()
	}

	// =====================================
	// RETURN RESPONSE
	// =====================================

	return &models.Ticket{

		TicketID: ticketID,

		Title: ticket.Title,

		CompanyName: ticket.CompanyName,

		CustomerName: ticket.CustomerName,

		EmployeeName: ticket.EmployeeName,

		ProjectName: ticket.ProjectName,

		ProjectID: ticket.ProjectID,

		AssignedTo: ticket.AssignedTo,

		TicketType: ticket.TicketType,

		Priority: ticket.Priority,

		Description: ticket.Description,

		SoNumber: ticket.SoNumber,

		Remarks: ticket.Remarks,

		Invoice: ticket.Invoice,

		Status: "Open",

		DueDate: ticket.DueDate,

		CreatedAt: time.Now().UTC(),

		UpdatedAt: time.Now().UTC(),

		TraceID: traceID,

		CreatedBy: &createdBy,

		UpdatedBy: &createdBy,
	}, nil
}

// GetTicketByID retrieves a ticket by ID with comments and attachments
func (s *TicketService) GetTicketByID(
	db *sql.DB,
	ticketID int,
) (*models.TicketDetail, error) {

	query := `
SELECT
	t.ticket_id,
	t.title,
	t.customer_name,
	t.employee_name,
	t.project_name,
	t.project_id,
	t.assigned_to,
	t.ticket_type,
	t.priority,
	t.description,
	t.so_number,
	t.remarks,
	t.invoice,
	t.status,
	t.due_date,
	t.created_at,
	t.updated_at,
	t.traceid,
	t.createdby,
	t.updatedby,
	t.company_name AS ticket_company_name,
	creator.company_name AS creator_company_name,
	creator.name AS creator_name,
	creator.email AS creator_email
FROM tickets t
LEFT JOIN UserMaster creator ON creator.user_id = t.createdby
WHERE t.ticket_id = @p1
`

	var (
		ticketIDOut        int
		title              string
		customerName       sql.NullString
		employeeName       sql.NullString
		projectName        sql.NullString
		projectID          sql.NullInt64
		assignedTo         sql.NullInt64
		ticketType         string
		priority           string
		description        sql.NullString
		soNumber           sql.NullString
		remarks            sql.NullString
		invoice            sql.NullString
		status             string
		dueDate            sql.NullTime
		createdAt          sql.NullTime
		updatedAt          sql.NullTime
		traceID            string
		createdBy          sql.NullInt64
		updatedBy          sql.NullInt64
		ticketCompanyName  sql.NullString
		creatorCompanyName sql.NullString
		creatorName        sql.NullString
		creatorEmail       sql.NullString
	)

	err := db.QueryRow(query, ticketID).Scan(
		&ticketIDOut,
		&title,
		&customerName,
		&employeeName,
		&projectName,
		&projectID,
		&assignedTo,
		&ticketType,
		&priority,
		&description,
		&soNumber,
		&remarks,
		&invoice,
		&status,
		&dueDate,
		&createdAt,
		&updatedAt,
		&traceID,
		&createdBy,
		&updatedBy,
		&ticketCompanyName,
		&creatorCompanyName,
		&creatorName,
		&creatorEmail,
	)

	if err == sql.ErrNoRows {
		return nil, ErrTicketNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get ticket: %w", err)
	}

	// Convert nullable types to pointers
	var customerNamePtr *string
	if customerName.Valid {
		customerNamePtr = &customerName.String
	}

	var employeeNamePtr *string
	if employeeName.Valid {
		employeeNamePtr = &employeeName.String
	}

	var projectNamePtr *string
	if projectName.Valid {
		projectNamePtr = &projectName.String
	}

	var descriptionPtr *string
	if description.Valid {
		descriptionPtr = &description.String
	}

	var soNumberPtr *string
	if soNumber.Valid {
		soNumberPtr = &soNumber.String
	}

	var remarksPtr *string
	if remarks.Valid {
		remarksPtr = &remarks.String
	}

	var invoicePtr *string

	if invoice.Valid {
		invoicePtr = &invoice.String
	}

	var projectIDPtr *int
	if projectID.Valid {
		id := int(projectID.Int64)
		projectIDPtr = &id
	}

	var assignedToPtr *int
	if assignedTo.Valid {
		id := int(assignedTo.Int64)
		assignedToPtr = &id
	}

	var dueDatePtr *time.Time
	if dueDate.Valid {
		dueDatePtr = &dueDate.Time
	}

	var createdAtPtr *time.Time
	if createdAt.Valid {
		createdAtPtr = &createdAt.Time
	}

	var updatedAtPtr *time.Time
	if updatedAt.Valid {
		updatedAtPtr = &updatedAt.Time
	}

	var createdByPtr *int
	if createdBy.Valid {
		id := int(createdBy.Int64)
		createdByPtr = &id
	}

	var updatedByPtr *int
	if updatedBy.Valid {
		id := int(updatedBy.Int64)
		updatedByPtr = &id
	}

	var ticketCompanyNamePtr *string
	if ticketCompanyName.Valid && strings.TrimSpace(ticketCompanyName.String) != "" {
		ticketCompanyNamePtr = &ticketCompanyName.String
	} else if creatorCompanyName.Valid && strings.TrimSpace(creatorCompanyName.String) != "" {
		creatorCompany := creatorCompanyName.String
		ticketCompanyNamePtr = &creatorCompany
	}

	var createdByNamePtr *string
	if creatorName.Valid {
		createdByNamePtr = &creatorName.String
	}

	var createdByEmailPtr *string
	if creatorEmail.Valid {
		createdByEmailPtr = &creatorEmail.String
	}

	// =====================================
	// GET ATTACHMENTS
	// =====================================
	attachmentRows, err := db.Query(`
	SELECT

		attachment_id,

		ticket_id,

		url,

		base64_data,

		file_name,

		file_type,

		created_at

	FROM attachments

	WHERE ticket_id = @p1
`,
		ticketID,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to get attachments: %w",
				err,
			)
	}

	defer attachmentRows.Close()

	var attachments []models.Attachment

	for attachmentRows.Next() {

		var attachment models.Attachment
		var url sql.NullString
		var base64Data sql.NullString
		var fileName sql.NullString
		var fileType sql.NullString

		err := attachmentRows.Scan(

			&attachment.AttachmentID,

			&attachment.TicketID,

			&url,

			&base64Data,

			&fileName,

			&fileType,

			&attachment.CreatedAt,
		)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to scan attachment: %w",
					err,
				)
		}

		// Set nullable fields
		if base64Data.Valid {

			attachment.Base64Data =
				&base64Data.String
		}

		if fileName.Valid {

			attachment.FileName =
				&fileName.String
		}

		if fileType.Valid {

			attachment.FileType =
				&fileType.String
		}

		attachments = append(
			attachments,
			attachment,
		)
	}

	return &models.TicketDetail{

		TicketID: ticketIDOut,

		Title: title,

		CustomerName: customerNamePtr,

		EmployeeName: employeeNamePtr,

		ProjectName: projectNamePtr,

		ProjectID: projectIDPtr,

		AssignedTo: assignedToPtr,

		TicketType: ticketType,

		Priority: priority,

		Description: descriptionPtr,

		SoNumber: soNumberPtr,

		Remarks: remarksPtr,

		Invoice: invoicePtr,

		Status: status,

		DueDate: dueDatePtr,

		CreatedAt: *createdAtPtr,

		UpdatedAt: *updatedAtPtr,

		TraceID: traceID,

		CreatedBy: createdByPtr,

		UpdatedBy: updatedByPtr,

		CompanyName: ticketCompanyNamePtr,

		CreatedByName: createdByNamePtr,

		CreatedByEmail: createdByEmailPtr,

		Attachments: attachments,
	}, nil
}

// GetTickets retrieves paginated tickets with filters using the stored procedure
// GetTickets retrieves paginated tickets with filters
func (s *TicketService) GetTickets(
	db *sql.DB,
	page int,
	pageSize int,
	status []string,
	ticketType string,
	priority []string,
	search string,
	ticketID int,
	customerName string,
	projectName string,
	companyName []string,
	assignedTo []int,
	fromDate string,
	toDate string,
	dueFilter string,
	sortBy string,
	sortOrder string,
	userID int,
	role string,
) (*models.TicketListResponse, error) {

	offset :=
		(page - 1) * pageSize

	// =========================================
	// VALIDATE TICKET ID
	// =========================================

	if ticketID < 0 {

		return nil,
			fmt.Errorf(
				"ticket ID cannot be negative",
			)
	}

	// =========================================
	// CHECK TICKET EXISTS
	// =========================================

	if ticketID > 0 {

		var exists int

		err := db.QueryRow(`
			SELECT COUNT(*)
			FROM tickets
			WHERE ticket_id = @p1
		`,
			ticketID,
		).Scan(
			&exists,
		)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to validate ticket ID: %w",
					err,
				)
		}

		if exists == 0 {

			return nil,
				fmt.Errorf(
					"ticket ID %d not found",
					ticketID,
				)
		}
	}

	// =========================================
	// GET USER COMPANY
	// =========================================

	var userCompany string

	err := db.QueryRow(`
    SELECT company_name
    FROM UserMaster
    WHERE user_id = @p1
`,
		userID,
	).Scan(&userCompany)

	if err != nil {
		return nil, fmt.Errorf("failed to get user company: %w", err)
	}

	// =========================================
	// BASE QUERY
	// =========================================

	query := `
SELECT

	t.ticket_id,

	t.title,

	t.customer_name,

	t.employee_name,

	t.project_name,

	t.company_name,

	creator.company_name AS creator_company_name,

	creator.name AS created_by_name,

	creator.email AS created_by_email,

	t.project_id,

	t.assigned_to,

	u.name AS assigned_to_name,

	t.ticket_type,

	t.priority,

	t.description,

	t.status,

	t.due_date,

	t.so_number,

	t.remarks,

	t.created_at,

	t.updated_at,

	t.traceid,

	t.createdby,

	t.updatedby

FROM tickets t

LEFT JOIN UserMaster u
	ON u.user_id = t.assigned_to

LEFT JOIN UserMaster creator
	ON creator.user_id = t.createdby

WHERE 1 = 1
`

	args := []interface{}{}

	paramIndex := 1

	// =========================================
	// USER FILTER
	// =========================================

	if strings.ToLower(role) != "superadmin" {

		if strings.EqualFold(strings.TrimSpace(userCompany), "Buson") {

			query += fmt.Sprintf(`
        AND
        (
            t.createdby = @p%d
            OR
            t.assigned_to = @p%d
        )
        `,
				paramIndex,
				paramIndex,
			)

			args = append(args, userID)

			paramIndex++

		} else {

			query += fmt.Sprintf(`
        AND
        (
            LTRIM(RTRIM(ISNULL(t.company_name, '')))
            =
            @p%d
        )
        `,
				paramIndex,
			)

			args = append(
				args,
				strings.TrimSpace(userCompany),
			)

			paramIndex++
		}
	}

	// =========================================
	// STATUS FILTER
	// =========================================

	if len(status) > 0 {
		placeholders := make([]string, len(status))
		for i := range status {
			placeholders[i] = fmt.Sprintf("@p%d", paramIndex+i)
		}

		query += fmt.Sprintf(
			" AND t.status IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range status {
			args = append(args, value)
		}

		paramIndex += len(status)
	}

	// =========================================
	// TICKET TYPE FILTER
	// =========================================

	if ticketType != "" {

		query += fmt.Sprintf(
			" AND t.ticket_type = @p%d",
			paramIndex,
		)

		args = append(
			args,
			ticketType,
		)

		paramIndex++
	}

	// =========================================
	// PRIORITY FILTER
	// =========================================

	if len(priority) > 0 {
		placeholders := make([]string, len(priority))
		for i := range priority {
			placeholders[i] = fmt.Sprintf("@p%d", paramIndex+i)
		}

		query += fmt.Sprintf(
			" AND t.priority IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range priority {
			args = append(args, value)
		}

		paramIndex += len(priority)
	}

	// =========================================
	// TICKET ID FILTER
	// =========================================

	if ticketID > 0 {

		query += fmt.Sprintf(
			" AND t.ticket_id = @p%d",
			paramIndex,
		)

		args = append(
			args,
			ticketID,
		)

		paramIndex++
	}

	// =========================================
	// CUSTOMER NAME FILTER
	// =========================================

	if customerName != "" {

		query += fmt.Sprintf(
			" AND t.customer_name LIKE @p%d",
			paramIndex,
		)

		args = append(
			args,
			"%"+customerName+"%",
		)

		paramIndex++
	}

	// =========================================
	// PROJECT NAME FILTER
	// =========================================

	if projectName != "" {

		query += fmt.Sprintf(
			" AND t.project_name LIKE @p%d",
			paramIndex,
		)

		args = append(
			args,
			"%"+projectName+"%",
		)

		paramIndex++
	}

	// =========================================
	// COMPANY NAME FILTER
	// =========================================

	if len(companyName) > 0 {
		placeholders := make([]string, len(companyName))
		for i := range companyName {
			placeholders[i] = fmt.Sprintf("@p%d", paramIndex+i)
		}

		query += fmt.Sprintf(
			" AND t.company_name IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range companyName {
			args = append(args, value)
		}

		paramIndex += len(companyName)
	}

	if len(assignedTo) > 0 {
		placeholders := make([]string, len(assignedTo))
		for i := range assignedTo {
			placeholders[i] = fmt.Sprintf("@p%d", paramIndex+i)
		}

		query += fmt.Sprintf(
			" AND t.assigned_to IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range assignedTo {
			args = append(args, value)
		}

		paramIndex += len(assignedTo)
	}

	// =========================================
	// FROM DATE FILTER
	// =========================================

	if fromDate != "" {

		query += fmt.Sprintf(
			" AND CAST(t.created_at AS DATE) >= @p%d",
			paramIndex,
		)

		args = append(
			args,
			fromDate,
		)

		paramIndex++
	}

	// =========================================
	// TO DATE FILTER
	// =========================================

	if toDate != "" {

		query += fmt.Sprintf(
			" AND CAST(t.created_at AS DATE) <= @p%d",
			paramIndex,
		)

		args = append(
			args,
			toDate,
		)

		paramIndex++
	}

	// =========================================
	// DUE FILTER
	// =========================================

	switch strings.ToLower(strings.TrimSpace(dueFilter)) {

	case "overdue":

		query += `
		AND t.status <> 'Closed'
		AND t.due_date IS NOT NULL
		AND t.due_date < GETUTCDATE()
	`

	case "duetoday":

		query += `
		AND t.status <> 'Closed'
		AND t.due_date IS NOT NULL
		AND CAST(t.due_date AS DATE) = CAST(GETUTCDATE() AS DATE)
	`

	case "upcoming":

		query += `
		AND t.status <> 'Closed'
		AND t.due_date IS NOT NULL
		AND CAST(t.due_date AS DATE) > CAST(GETUTCDATE() AS DATE)
	`

	default:
		// All (no filter)

	}

	// =========================================
	// SEARCH FILTER
	// =========================================

	if search != "" {

		query += fmt.Sprintf(`
		AND (
			t.title LIKE @p%d
			OR t.description LIKE @p%d
			OR t.project_name LIKE @p%d
			OR t.customer_name LIKE @p%d
			OR t.employee_name LIKE @p%d
			OR t.company_name LIKE @p%d
			OR creator.name LIKE @p%d
			OR creator.email LIKE @p%d
		)
		`,
			paramIndex,
			paramIndex,
			paramIndex,
			paramIndex,
			paramIndex,
			paramIndex,
			paramIndex,
			paramIndex,
		)

		searchPattern :=
			"%" + search + "%"

		args = append(
			args,
			searchPattern,
		)

		paramIndex++
	}

	// =========================================
	// SORTING
	// =========================================

	allowedSortColumns :=
		map[string]bool{

			"ticket_id":  true,
			"created_at": true,
			"updated_at": true,
			"title":      true,
			"priority":   true,
			"status":     true,
		}

	if !allowedSortColumns[sortBy] {

		sortBy =
			"created_at"
	}

	if sortOrder != "ASC" &&
		sortOrder != "DESC" {

		sortOrder =
			"DESC"
	}

	query += fmt.Sprintf(
		" ORDER BY t.%s %s",
		sortBy,
		sortOrder,
	)

	// =========================================
	// PAGINATION
	// =========================================

	query += fmt.Sprintf(`
	OFFSET @p%d ROWS
	FETCH NEXT @p%d ROWS ONLY
	`,
		paramIndex,
		paramIndex+1,
	)

	args = append(
		args,
		offset,
		pageSize,
	)

	// =========================================
	// EXECUTE QUERY
	// =========================================

	rows, err :=
		db.Query(
			query,
			args...,
		)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to get tickets: %w",
				err,
			)
	}

	defer rows.Close()

	var tickets []models.Ticket

	for rows.Next() {

		var ticket models.Ticket

		var (
			customerNameDB sql.NullString
			employeeName   sql.NullString
			projectNameDB  sql.NullString
			description    sql.NullString
			companyNameDB  sql.NullString

			createdByCompanyName sql.NullString
			createdByName        sql.NullString
			createdByEmail       sql.NullString

			projectID      sql.NullInt64
			assignedTo     sql.NullInt64
			assignedToName sql.NullString

			dueDate sql.NullTime

			soNumber sql.NullString
			remarks  sql.NullString

			createdAt sql.NullTime
			updatedAt sql.NullTime

			createdBy sql.NullInt64
			updatedBy sql.NullInt64
		)

		err := rows.Scan(
			&ticket.TicketID,
			&ticket.Title,
			&customerNameDB,
			&employeeName,
			&projectNameDB,
			&companyNameDB,
			&createdByCompanyName,
			&createdByName,
			&createdByEmail,
			&projectID,
			&assignedTo,
			&assignedToName,
			&ticket.TicketType,
			&ticket.Priority,
			&description,
			&ticket.Status,
			&dueDate,
			&soNumber,
			&remarks,
			&createdAt,
			&updatedAt,
			&ticket.TraceID,
			&createdBy,
			&updatedBy,
		)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to scan ticket: %w",
					err,
				)
		}

		if customerNameDB.Valid {

			ticket.CustomerName =
				&customerNameDB.String
		}

		if employeeName.Valid {

			ticket.EmployeeName =
				&employeeName.String
		}

		if projectNameDB.Valid {

			ticket.ProjectName =
				&projectNameDB.String
		}

		if companyNameDB.Valid && strings.TrimSpace(companyNameDB.String) != "" {
			ticket.CompanyName =
				&companyNameDB.String
		} else if createdByCompanyName.Valid && strings.TrimSpace(createdByCompanyName.String) != "" {
			creatorCompany := createdByCompanyName.String
			ticket.CompanyName =
				&creatorCompany
		}

		if createdByName.Valid {

			ticket.CreatedByName =
				&createdByName.String
		}

		if createdByEmail.Valid {

			ticket.CreatedByEmail =
				&createdByEmail.String
		}

		if description.Valid {

			ticket.Description =
				&description.String
		}

		if remarks.Valid {

			ticket.Remarks =
				&remarks.String

		}

		if projectID.Valid {

			id := int(projectID.Int64)

			ticket.ProjectID =
				&id
		}

		if assignedTo.Valid {

			id := int(assignedTo.Int64)

			ticket.AssignedTo =
				&id
		}

		if assignedToName.Valid {

			ticket.AssignedToName =
				&assignedToName.String
		}

		if dueDate.Valid {

			ticket.DueDate =
				&dueDate.Time
		}

		if createdAt.Valid {

			ticket.CreatedAt =
				createdAt.Time
		}

		if updatedAt.Valid {

			ticket.UpdatedAt =
				updatedAt.Time
		}

		if createdBy.Valid {

			id := int(createdBy.Int64)

			ticket.CreatedBy =
				&id
		}

		if updatedBy.Valid {

			id := int(updatedBy.Int64)

			ticket.UpdatedBy =
				&id
		}

		tickets = append(
			tickets,
			ticket,
		)
	}

	// =========================================
	// COUNT QUERY
	// =========================================

	countQuery := `
	SELECT COUNT(*)

	FROM tickets t

	LEFT JOIN UserMaster creator
		ON creator.user_id = t.createdby

	WHERE 1 = 1
	`

	countArgs := []interface{}{}

	countIndex := 1

	if !strings.EqualFold(role, "superadmin") {

		if strings.EqualFold(strings.TrimSpace(userCompany), "Buson") {

			countQuery += fmt.Sprintf(`
		AND
		(
			t.createdby = @p%d
			OR
			t.assigned_to = @p%d
		)
		`,
				countIndex,
				countIndex,
			)

			countArgs = append(
				countArgs,
				userID,
			)

			countIndex++

		} else {

			countQuery += fmt.Sprintf(`
		AND
		(
			LTRIM(RTRIM(ISNULL(t.company_name, '')))
			=
			@p%d
		)
		`,
				countIndex,
			)

			countArgs = append(
				countArgs,
				strings.TrimSpace(userCompany),
			)

			countIndex++
		}
	}
	if len(status) > 0 {
		placeholders := make([]string, len(status))
		for i := range status {
			placeholders[i] = fmt.Sprintf("@p%d", countIndex+i)
		}

		countQuery += fmt.Sprintf(
			" AND t.status IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range status {
			countArgs = append(countArgs, value)
		}

		countIndex += len(status)
	}

	if ticketType != "" {

		countQuery += fmt.Sprintf(
			" AND t.ticket_type = @p%d",
			countIndex,
		)

		countArgs = append(
			countArgs,
			ticketType,
		)

		countIndex++
	}

	if len(priority) > 0 {
		placeholders := make([]string, len(priority))
		for i := range priority {
			placeholders[i] = fmt.Sprintf("@p%d", countIndex+i)
		}

		countQuery += fmt.Sprintf(
			" AND t.priority IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range priority {
			countArgs = append(countArgs, value)
		}

		countIndex += len(priority)
	}

	if ticketID > 0 {

		countQuery += fmt.Sprintf(
			" AND t.ticket_id = @p%d",
			countIndex,
		)

		countArgs = append(
			countArgs,
			ticketID,
		)

		countIndex++
	}

	if customerName != "" {

		countQuery += fmt.Sprintf(
			" AND t.customer_name LIKE @p%d",
			countIndex,
		)

		countArgs = append(
			countArgs,
			"%"+customerName+"%",
		)

		countIndex++
	}

	if projectName != "" {

		countQuery += fmt.Sprintf(
			" AND t.project_name LIKE @p%d",
			countIndex,
		)

		countArgs = append(
			countArgs,
			"%"+projectName+"%",
		)

		countIndex++
	}

	if len(companyName) > 0 {
		placeholders := make([]string, len(companyName))
		for i := range companyName {
			placeholders[i] = fmt.Sprintf("@p%d", countIndex+i)
		}

		countQuery += fmt.Sprintf(
			" AND t.company_name IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range companyName {
			countArgs = append(countArgs, value)
		}

		countIndex += len(companyName)
	}

	if len(assignedTo) > 0 {
		placeholders := make([]string, len(assignedTo))
		for i := range assignedTo {
			placeholders[i] = fmt.Sprintf("@p%d", countIndex+i)
		}

		countQuery += fmt.Sprintf(
			" AND t.assigned_to IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range assignedTo {
			countArgs = append(countArgs, value)
		}

		countIndex += len(assignedTo)
	}

	if fromDate != "" {

		countQuery += fmt.Sprintf(
			" AND CAST(t.created_at AS DATE) >= @p%d",
			countIndex,
		)

		countArgs = append(
			countArgs,
			fromDate,
		)

		countIndex++
	}

	if toDate != "" {

		countQuery += fmt.Sprintf(
			" AND CAST(t.created_at AS DATE) <= @p%d",
			countIndex,
		)

		countArgs = append(
			countArgs,
			toDate,
		)

		countIndex++
	}

	// =========================================
	// DUE FILTER
	// =========================================

	switch strings.ToLower(strings.TrimSpace(dueFilter)) {

	case "overdue":

		countQuery += `
		AND
		t.status <> 'Closed'
		AND
		t.due_date IS NOT NULL
		AND
		t.due_date < GETUTCDATE()
	`

	case "duetoday":

		countQuery += `
		AND
		t.status <> 'Closed'
		AND
		t.due_date IS NOT NULL
		AND
		CAST(t.due_date AS DATE) =
		CAST(GETUTCDATE() AS DATE)
	`

	case "upcoming":

		countQuery += `
		AND
		t.status <> 'Closed'
		AND
		t.due_date IS NOT NULL
		AND
		CAST(t.due_date AS DATE) > CAST(GETUTCDATE() AS DATE)
	`

	default:
		// All -> no filter
	}

	if search != "" {

		countQuery += fmt.Sprintf(`
		AND (
			t.title LIKE @p%d
			OR t.description LIKE @p%d
			OR t.project_name LIKE @p%d
			OR t.customer_name LIKE @p%d
			OR t.employee_name LIKE @p%d
			OR t.company_name LIKE @p%d
		)
		`,
			countIndex,
			countIndex,
			countIndex,
			countIndex,
			countIndex,
			countIndex,
		)

		searchPattern :=
			"%" + search + "%"

		countArgs = append(
			countArgs,
			searchPattern,
		)

		countIndex++
	}

	var totalItems int

	err = db.QueryRow(
		countQuery,
		countArgs...,
	).Scan(
		&totalItems,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to count tickets: %w",
				err,
			)
	}

	totalPages := 0

	if totalItems > 0 {

		totalPages =
			(totalItems + pageSize - 1) /
				pageSize
	}

	// =========================================
	// STATS QUERY
	// =========================================

	statsQuery := `
SELECT

    COUNT(*) AS total_items,

    -- =================================
    -- STATUS COUNTS
    -- =================================

    ISNULL(SUM(
        CASE
            WHEN t.status = 'Open'
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN t.status = 'Closed'
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN t.status = 'OnHold'
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN t.status = 'InProgress'
            THEN 1
            ELSE 0
        END
    ), 0),

    -- =================================
    -- PRIORITY COUNTS
    -- =================================

    ISNULL(SUM(
        CASE
            WHEN LOWER(t.priority) = 'critical'
                AND t.status NOT IN ('Closed', 'OnHold')
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN LOWER(t.priority) = 'high'
                AND t.status NOT IN ('Closed', 'OnHold')
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN LOWER(t.priority) = 'medium'
                AND t.status NOT IN ('Closed', 'OnHold')
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN LOWER(t.priority) = 'low'
                AND t.status NOT IN ('Closed', 'OnHold')
            THEN 1
            ELSE 0
        END
    ), 0),

    -- =================================
    -- LAST 30 DAY COUNTS
    -- =================================

    ISNULL(SUM(
        CASE
            WHEN t.created_at < DATEADD(day, -30, CAST(GETDATE() AS DATE))
                AND t.status NOT IN ('Closed', 'OnHold')
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN t.created_at >= DATEADD(day, -30, CAST(GETDATE() AS DATE))
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN t.created_at >= DATEADD(day, -30, CAST(GETDATE() AS DATE))
                AND t.status = 'Closed'
            THEN 1
            ELSE 0
        END
    ), 0),

    ISNULL(SUM(
        CASE
            WHEN t.created_at >= DATEADD(day, -30, CAST(GETDATE() AS DATE))
                AND t.status = 'OnHold'
            THEN 1
            ELSE 0
        END
    ), 0)

FROM tickets t

WHERE 1 = 1
`

	statsArgs := []interface{}{}

	statsIndex := 1
	if !strings.EqualFold(role, "superadmin") {

		if strings.EqualFold(strings.TrimSpace(userCompany), "Buson") {

			statsQuery += fmt.Sprintf(`
		AND
		(
			t.createdby = @p%d
			OR
			t.assigned_to = @p%d
		)
		`,
				statsIndex,
				statsIndex,
			)

			statsArgs = append(
				statsArgs,
				userID,
			)

			statsIndex++

		} else {

			statsQuery += fmt.Sprintf(`
		AND
		(
			LTRIM(RTRIM(ISNULL(t.company_name, '')))
			=
			@p%d
		)
		`,
				statsIndex,
			)

			statsArgs = append(
				statsArgs,
				strings.TrimSpace(userCompany),
			)

			statsIndex++
		}
	}

	if len(status) > 0 {
		placeholders := make([]string, len(status))
		for i := range status {
			placeholders[i] = fmt.Sprintf("@p%d", statsIndex+i)
		}

		statsQuery += fmt.Sprintf(
			" AND t.status IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range status {
			statsArgs = append(statsArgs, value)
		}

		statsIndex += len(status)
	}

	if ticketType != "" {

		statsQuery += fmt.Sprintf(
			" AND t.ticket_type = @p%d",
			statsIndex,
		)

		statsArgs = append(
			statsArgs,
			ticketType,
		)

		statsIndex++
	}

	if len(priority) > 0 {
		placeholders := make([]string, len(priority))
		for i := range priority {
			placeholders[i] = fmt.Sprintf("@p%d", statsIndex+i)
		}

		statsQuery += fmt.Sprintf(
			" AND t.priority IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range priority {
			statsArgs = append(statsArgs, value)
		}

		statsIndex += len(priority)
	}

	if ticketID > 0 {

		statsQuery += fmt.Sprintf(
			" AND t.ticket_id = @p%d",
			statsIndex,
		)

		statsArgs = append(
			statsArgs,
			ticketID,
		)

		statsIndex++
	}

	if customerName != "" {

		statsQuery += fmt.Sprintf(
			" AND t.customer_name LIKE @p%d",
			statsIndex,
		)

		statsArgs = append(
			statsArgs,
			"%"+customerName+"%",
		)

		statsIndex++
	}

	if projectName != "" {

		statsQuery += fmt.Sprintf(
			" AND t.project_name LIKE @p%d",
			statsIndex,
		)

		statsArgs = append(
			statsArgs,
			"%"+projectName+"%",
		)

		statsIndex++
	}

	if len(companyName) > 0 {
		placeholders := make([]string, len(companyName))
		for i := range companyName {
			placeholders[i] = fmt.Sprintf("@p%d", statsIndex+i)
		}

		statsQuery += fmt.Sprintf(
			" AND t.company_name IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range companyName {
			statsArgs = append(statsArgs, value)
		}

		statsIndex += len(companyName)
	}

	if len(assignedTo) > 0 {
		placeholders := make([]string, len(assignedTo))
		for i := range assignedTo {
			placeholders[i] = fmt.Sprintf("@p%d", statsIndex+i)
		}

		statsQuery += fmt.Sprintf(
			" AND t.assigned_to IN (%s)",
			strings.Join(placeholders, ","),
		)

		for _, value := range assignedTo {
			statsArgs = append(statsArgs, value)
		}

		statsIndex += len(assignedTo)
	}

	if fromDate != "" {

		statsQuery += fmt.Sprintf(
			" AND CAST(t.created_at AS DATE) >= @p%d",
			statsIndex,
		)

		statsArgs = append(
			statsArgs,
			fromDate,
		)

		statsIndex++
	}

	if toDate != "" {

		statsQuery += fmt.Sprintf(
			" AND CAST(t.created_at AS DATE) <= @p%d",
			statsIndex,
		)

		statsArgs = append(
			statsArgs,
			toDate,
		)

		statsIndex++
	}

	switch strings.ToLower(strings.TrimSpace(dueFilter)) {

	case "overdue":

		statsQuery += `
        AND
        t.status <> 'Closed'
        AND
        t.due_date IS NOT NULL
        AND
        t.due_date < GETUTCDATE()
    `

	case "duetoday":

		statsQuery += `
        AND
        t.status <> 'Closed'
        AND
        t.due_date IS NOT NULL
        AND
        CAST(t.due_date AS DATE) =
        CAST(GETUTCDATE() AS DATE)
    `

	case "upcoming":

		statsQuery += `
        AND
        t.status <> 'Closed'
        AND
        t.due_date IS NOT NULL
        AND
        CAST(t.due_date AS DATE) > CAST(GETUTCDATE() AS DATE)
    `

	default:
		// All
	}

	var stats models.TicketStats

	err = db.QueryRow(
		statsQuery,
		statsArgs...,
	).Scan(
		&stats.TotalItems,
		&stats.OpenCount,
		&stats.ClosedCount,
		&stats.OnHoldCount,
		&stats.InProgressCount,
		&stats.CriticalCount,
		&stats.HighCount,
		&stats.MediumCount,
		&stats.LowCount,
		&stats.TotalBefore30Days,
		&stats.TotalLast30Days,
		&stats.ClosedLast30Days,
		&stats.OnHoldLast30Days,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to get ticket stats: %w",
				err,
			)
	}

	return &models.TicketListResponse{

		Tickets: tickets,

		Pagination: models.Pagination{

			Page: page,

			PageSize: pageSize,

			TotalItems: totalItems,

			TotalPages: totalPages,
		},

		Stats: stats,
	}, nil
}

func (s *TicketService) GetTicketHistory(
	db *sql.DB,
	ticketID int,
) ([]models.TicketHistory, error) {

	rows, err := db.Query(`
		EXEC sp_GetTicketHistory
			@ticket_id = @p1
	`,
		ticketID,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to get ticket history: %w",
				err,
			)
	}

	defer rows.Close()

	var history []models.TicketHistory

	for rows.Next() {

		var item models.TicketHistory

		var (
			fieldName      sql.NullString
			oldValue       sql.NullString
			newValue       sql.NullString
			remarks        sql.NullString
			changedByName  sql.NullString
			changedByEmail sql.NullString
		)

		err := rows.Scan(

			&item.HistoryID,

			&item.TicketID,

			&item.ActionType,

			&fieldName,

			&oldValue,

			&newValue,

			&remarks,

			&item.ChangedBy,

			&changedByName,

			&changedByEmail,

			&item.ChangedAt,

			&item.TraceID,
		)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to scan ticket history: %w",
					err,
				)
		}

		if fieldName.Valid {

			item.FieldName = &fieldName.String
		}

		if oldValue.Valid {

			item.OldValue = &oldValue.String
		}

		if newValue.Valid {

			item.NewValue = &newValue.String
		}

		if remarks.Valid {

			item.Remarks = &remarks.String
		}

		if changedByName.Valid {

			item.ChangedByName = &changedByName.String
		}

		if changedByEmail.Valid {

			item.ChangedByEmail = &changedByEmail.String
		}

		history = append(
			history,
			item,
		)
	}

	if err = rows.Err(); err != nil {

		return nil,
			fmt.Errorf(
				"failed to read ticket history: %w",
				err,
			)
	}

	return history, nil
}

func (s *TicketService) AddTicketHistory(
	db *sql.DB,
	ticketID int,
	actionType string,
	fieldName string,
	oldValue string,
	newValue string,
	remarks *string,
	changedBy int,
) error {

	_, err := db.Exec(`
		EXEC sp_AddTicketHistory
			@ticket_id = @p1,
			@action_type = @p2,
			@field_name = @p3,
			@old_value = @p4,
			@new_value = @p5,
			@remarks = @p6,
			@changed_by = @p7
	`,
		ticketID,
		actionType,
		fieldName,
		oldValue,
		newValue,
		remarks,
		changedBy,
	)

	return err
}

func (s *TicketService) GetUserName(
	db *sql.DB,
	userID int,
) string {

	var name sql.NullString

	err := db.QueryRow(`
		SELECT name
		FROM UserMaster
		WHERE user_id=@p1
	`, userID).Scan(&name)

	if err != nil || !name.Valid {
		return ""
	}

	return name.String
}

// UpdateTicket updates an existing ticket
func (s *TicketService) UpdateTicket(
	db *sql.DB,
	ticketID int,
	req *models.TicketUpdate,
	updatedBy int,
) (*models.Ticket, error) {

	existing, err := s.GetTicketByID(
		db,
		ticketID,
	)

	if err != nil {
		return nil, err
	}

	// =====================================
	// MERGE FIELDS
	// =====================================

	title := existing.Title

	if req.Title != nil {
		title = *req.Title
	}

	customerName := existing.CustomerName

	if req.CustomerName != nil {
		customerName = req.CustomerName
	}

	employeeName := existing.EmployeeName

	if req.EmployeeName != nil {
		employeeName = req.EmployeeName
	}

	projectName := existing.ProjectName

	if req.ProjectName != nil {
		projectName = req.ProjectName
	}

	projectID := existing.ProjectID

	if req.ProjectID != nil {
		projectID = req.ProjectID
	}

	assignedTo := existing.AssignedTo

	if req.AssignedTo != nil {
		assignedTo = req.AssignedTo
	}

	ticketType := existing.TicketType

	if req.TicketType != nil {
		ticketType = *req.TicketType
	}

	priority := existing.Priority

	if req.Priority != nil {
		priority = *req.Priority
	}

	description := existing.Description

	if req.Description != nil {
		description = req.Description
	}

	status := existing.Status

	if req.Status != nil {
		status = *req.Status
	}

	dueDate := existing.DueDate

	if req.DueDate != nil {
		dueDate = req.DueDate
	}

	soNumber := existing.SoNumber

	if req.SoNumber != nil {
		soNumber = req.SoNumber
	}

	remarks := existing.Remarks

	if req.Remarks != nil {
		remarks = req.Remarks
	}

	invoice := existing.Invoice

	if req.Invoice != nil {
		invoice = req.Invoice
	}

	// =====================================
	// UPDATE TICKET
	// =====================================

	_, err = db.Exec(`

		EXEC sp_UpdateTicket

			@ticket_id = @p1,

			@title = @p2,

			@customer_name = @p3,

			@employee_name = @p4,

			@project_name = @p5,

			@project_id = @p6,

			@assigned_to = @p7,

			@ticket_type = @p8,

			@priority = @p9,

			@description = @p10,

			@status = @p11,

			@due_date = @p12,

			@so_number = @p13,

			@remarks = @p14,

			@updated_by = @p15,

			@invoice = @p16

	`,
		ticketID,

		title,

		customerName,

		employeeName,

		projectName,

		projectID,

		assignedTo,

		ticketType,

		priority,

		description,

		status,

		dueDate,

		soNumber,

		remarks,

		updatedBy,

		invoice,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to update ticket: %w",
				err,
			)
	}

	notificationService := NewNotificationService()

	// =====================================
	// CREATE ASSIGNMENT NOTIFICATION
	// =====================================

	if assignedTo != nil {

		assignmentChanged := false

		if existing.AssignedTo == nil {

			assignmentChanged = true

		} else if *existing.AssignedTo != *assignedTo {

			assignmentChanged = true

		}

		if assignmentChanged {

			err := notificationService.CreateNotification(

				db,

				*assignedTo,

				int64(ticketID),

				"Ticket Assigned",

				fmt.Sprintf(
					"Ticket #%d (%s) has been assigned to you.",
					ticketID,
					title,
				),

				"ASSIGNED",
			)

			if err != nil {

				log.Println(
					"Failed to create notification:",
					err,
				)

			}
		}
	}

	if existing.Title != title {

		_ = s.AddTicketHistory(
			db,
			ticketID,
			"Title Changed",
			"title",
			existing.Title,
			title,
			nil,
			updatedBy,
		)
	}

	if existing.AssignedTo != nil &&
		assignedTo != nil &&
		*existing.AssignedTo != *assignedTo {

		oldUser := s.GetUserName(
			db,
			*existing.AssignedTo,
		)

		newUser := s.GetUserName(
			db,
			*assignedTo,
		)

		_ = s.AddTicketHistory(
			db,
			ticketID,
			"Assignment Changed",
			"assigned_to",
			oldUser,
			newUser,
			nil,
			updatedBy,
		)
	}

	if existing.TicketType != ticketType {

		_ = s.AddTicketHistory(
			db,
			ticketID,
			"Ticket Type Changed",
			"ticket_type",
			existing.TicketType,
			ticketType,
			nil,
			updatedBy,
		)
	}

	if existing.Priority != priority {

		_ = s.AddTicketHistory(
			db,
			ticketID,
			"Priority Changed",
			"priority",
			existing.Priority,
			priority,
			nil,
			updatedBy,
		)
	}

	if existing.Status != status {

		_ = s.AddTicketHistory(
			db,
			ticketID,
			"Status Changed",
			"status",
			existing.Status,
			status,
			nil,
			updatedBy,
		)
	}

	if existing.DueDate != nil &&
		dueDate != nil &&
		!existing.DueDate.Equal(*dueDate) {

		_ = s.AddTicketHistory(
			db,
			ticketID,
			"Due Date Changed",
			"due_date",
			existing.DueDate.Format("2006-01-02"),
			dueDate.Format("2006-01-02"),
			nil,
			updatedBy,
		)
	}

	if existing.Remarks != remarks {

		oldRemarks := ""
		if existing.Remarks != nil {
			oldRemarks = *existing.Remarks
		}

		newRemarks := ""
		if remarks != nil {
			newRemarks = *remarks
		}

		if oldRemarks != newRemarks {
			_ = s.AddTicketHistory(
				db,
				ticketID,
				"Remarks Updated",
				"remarks",
				oldRemarks,
				newRemarks,
				nil,
				updatedBy,
			)
		}
	}

	if existing.Status != "Closed" && status == "Closed" {
		var recipientEmails []string

		if existing.CreatedByEmail != nil {
			recipientEmails = append(recipientEmails, *existing.CreatedByEmail)
		}

		var ccEmails []string

		if existing.CompanyName != nil {

			var companyEmails sql.NullString

			err := db.QueryRow(`
		SELECT TOP 1 company_email
		FROM CompanyMaster
		WHERE company_name = @p1
		  AND company_email IS NOT NULL
	`, *existing.CompanyName).Scan(&companyEmails)

			if err == nil && companyEmails.Valid && companyEmails.String != "" {

				for _, email := range strings.Split(companyEmails.String, ",") {

					email = strings.TrimSpace(email)

					if email != "" {
						ccEmails = append(ccEmails, email)
					}
				}

			} else if err != nil && err != sql.ErrNoRows {

				fmt.Println("FAILED TO QUERY COMPANY EMAIL:", err)
			}
		}

		if len(recipientEmails) > 0 {

			emailSet := make(map[string]struct{})

			var uniqueTo []string

			for _, email := range recipientEmails {

				email = strings.TrimSpace(email)

				if email == "" {
					continue
				}

				if _, found := emailSet[email]; !found {
					emailSet[email] = struct{}{}
					uniqueTo = append(uniqueTo, email)
				}
			}

			emailSet = make(map[string]struct{})

			var uniqueCc []string

			for _, email := range ccEmails {

				email = strings.TrimSpace(email)

				if email == "" {
					continue
				}

				if _, found := emailSet[email]; !found {
					emailSet[email] = struct{}{}
					uniqueCc = append(uniqueCc, email)
				}
			}

			emailService := NewEmailService()

			go func() {
				if err := emailService.SendTicketClosedEmail(
					uniqueTo,
					uniqueCc,
					ticketID,
					title,
					*existing.CompanyName,
				); err != nil {

					fmt.Println("CLOSED TICKET EMAIL ERROR:", err)
				}
			}()
		}
	}
	// =====================================
	// RETURN RESPONSE
	// =====================================

	return &models.Ticket{

		TicketID: ticketID,

		Title: title,

		CustomerName: customerName,

		EmployeeName: employeeName,

		ProjectName: projectName,

		ProjectID: projectID,

		AssignedTo: assignedTo,

		TicketType: ticketType,

		Priority: priority,

		Description: description,

		Status: status,

		DueDate: dueDate,

		SoNumber: soNumber,

		Remarks: remarks,

		Invoice: invoice,

		CreatedAt: existing.CreatedAt,

		UpdatedAt: time.Now().UTC(),

		TraceID: existing.TraceID,

		CreatedBy: existing.CreatedBy,

		UpdatedBy: &updatedBy,
	}, nil
}

// DeleteTicket deletes a ticket
func (s *TicketService) DeleteTicket(db *sql.DB, ticketID int, isSoftDelete bool) error {
	var err error
	if isSoftDelete {
		_, err = db.Exec("EXEC sp_DeleteTicket @ticket_id = ?", ticketID)
	} else {
		_, err = db.Exec("DELETE FROM tickets WHERE ticket_id = ?", ticketID)
	}

	if err != nil {
		return fmt.Errorf("failed to delete ticket: %w", err)
	}

	return nil
}

// AddComment adds a comment to a ticket
func (s *TicketService) AddComment(
	db *sql.DB,
	ticketID int,
	comment *models.CommentCreate,
	createdBy int,
) (*models.Comment, error) {

	// =====================================
	// OUTPUT VARIABLES
	// =====================================

	var (
		commentID int
		traceID   string
	)

	// =====================================
	// EXECUTE STORED PROCEDURE
	// =====================================

	err := db.QueryRow(`

		EXEC sp_AddComment
			@ticket_id = @p1,
			@user_name = @p2,
			@message = @p3,
			@comment_type = @p4,
			@created_by = @p5

	`,
		ticketID,
		comment.UserName,
		comment.Message,
		comment.CommentType,
		createdBy,
	).Scan(
		&commentID,
		&traceID,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to add comment: %w",
				err,
			)
	}

	// =====================================
	// SAVE COMMENT ATTACHMENTS
	// =====================================

	for _, attachment := range comment.Attachments {

		if attachment.Base64Data != nil {

			_, err :=
				s.AddCommentAttachmentFromBase64(
					db,
					commentID,
					*attachment.Base64Data,
					*attachment.FileName,
					*attachment.FileType,
					createdBy,
				)

			if err != nil {

				return nil,
					fmt.Errorf(
						"failed to save comment attachment: %w",
						err,
					)
			}
		}
	}

	// =====================================
	// RETURN RESPONSE
	// =====================================

	return &models.Comment{

		CommentID: commentID,

		TicketID: ticketID,

		UserName: comment.UserName,

		Message: comment.Message,

		CommentType: comment.CommentType,

		CreatedAt: time.Now().UTC(),

		TraceID: traceID,

		CreatedBy: &createdBy,
	}, nil
}

// UpdateComment updates a comment
func (s *TicketService) UpdateComment(db *sql.DB, commentID int, comment *models.CommentCreate, updatedBy int) (*models.Comment, error) {
	_, err := db.Exec(`
		EXEC sp_UpdateComment
			@comment_id = ?,
			@user_name = ?,
			@message = ?,
			@updated_by = ?
	`, commentID, comment.UserName, comment.Message, updatedBy)

	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	return &models.Comment{
		CommentID: commentID,
		UserName:  comment.UserName,
		Message:   comment.Message,
		UpdatedBy: &updatedBy,
	}, nil
}

// DeleteComment deletes a comment
func (s *TicketService) DeleteComment(
	db *sql.DB,
	commentID int,
) error {

	result, err :=
		db.Exec(
			`
			EXEC sp_DeleteComment
				@comment_id = @p1
			`,
			commentID,
		)

	if err != nil {

		return fmt.Errorf(
			"failed to delete comment: %w",
			err,
		)
	}

	rowsAffected, err :=
		result.RowsAffected()

	if err != nil {

		return fmt.Errorf(
			"failed to get rows affected: %w",
			err,
		)
	}

	if rowsAffected == 0 {

		return errors.New(
			"comment not found",
		)
	}

	return nil
}

// AddAttachment adds an attachment to a ticket or comment
func (s *TicketService) AddAttachment(db *sql.DB, ticketID, commentID *int, url string, createdBy int) (*models.Attachment, error) {
	var attachmentID int
	var traceID string

	if commentID != nil && *commentID > 0 {
		// Add to comment
		var attachmentIDOut sql.NullInt64
		var traceIDOut sql.NullString
		err := db.QueryRow(`
			EXEC sp_AddCommentAttachment
				@comment_id = ?,
				@url = ?,
				@created_by = ?,
				@attachment_id = @attachment_id OUTPUT,
				@traceid = @traceid OUTPUT
		`, *commentID, url, createdBy, &attachmentIDOut, &traceIDOut).Scan(&attachmentID, &traceID)
		if err != nil {
			return nil, fmt.Errorf("failed to add comment attachment: %w", err)
		}

		return &models.Attachment{
			AttachmentID: attachmentID,
			URL:          url,
			CreatedAt:    time.Now().UTC(),
			CommentID:    commentID,
		}, nil
	}

	// Add to ticket
	var attachmentIDOut sql.NullInt64
	var traceIDOut sql.NullString
	err := db.QueryRow(`
		EXEC sp_AddTicketAttachment
			@ticket_id = ?,
			@url = ?,
			@created_by = ?,
			@attachment_id = @attachment_id OUTPUT,
			@traceid = @traceid OUTPUT
	`, *ticketID, url, createdBy, &attachmentIDOut, &traceIDOut).Scan(&attachmentID, &traceID)

	if err != nil {
		return nil, fmt.Errorf("failed to add ticket attachment: %w", err)
	}

	return &models.Attachment{
		AttachmentID: attachmentID,
		TicketID:     ticketID,
		URL:          url,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// AddAttachmentFromFile adds an attachment from a file upload
func (s *TicketService) AddAttachmentFromFile(
	db *sql.DB,
	ticketID int,
	file *multipart.FileHeader,
	createdBy int,
) (*models.Attachment, error) {

	// =====================================
	// CREATE UPLOAD DIRECTORY
	// =====================================

	uploadsDir := "/var/www/ticket-api/uploads"

	if err := os.MkdirAll(
		uploadsDir,
		0755,
	); err != nil {

		return nil,
			fmt.Errorf(
				"failed to create uploads directory: %w",
				err,
			)
	}

	// =====================================
	// OPEN UPLOADED FILE
	// =====================================

	src, err := file.Open()

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to open uploaded file: %w",
				err,
			)
	}

	defer src.Close()

	// =====================================
	// SAFE FILE NAME
	// =====================================

	ext := filepath.Ext(
		file.Filename,
	)

	safeFileName := fmt.Sprintf(
		"%d%s",
		time.Now().UnixNano(),
		ext,
	)

	safeFileName = strings.ReplaceAll(
		safeFileName,
		" ",
		"_",
	)

	// =====================================
	// FILE SAVE PATH
	// =====================================

	filePath := filepath.Join(
		uploadsDir,
		safeFileName,
	)

	// =====================================
	// CREATE DESTINATION FILE
	// =====================================

	dst, err := os.Create(
		filePath,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to create file on disk: %w",
				err,
			)
	}

	defer dst.Close()

	// =====================================
	// COPY FILE CONTENT
	// =====================================

	if _, err := io.Copy(
		dst,
		src,
	); err != nil {

		return nil,
			fmt.Errorf(
				"failed to save file: %w",
				err,
			)
	}

	// =====================================
	// FULL URL
	// =====================================

	fullURL := fmt.Sprintf(
		"http://164.52.217.188:8082/uploads/%s",
		safeFileName,
	)

	// =====================================
	// SAVE IN DATABASE
	// =====================================

	var (
		attachmentID int
		traceID      string
	)

	err = db.QueryRow(`
		DECLARE @attachment_id INT;
		DECLARE @traceid UNIQUEIDENTIFIER;

		EXEC sp_AddTicketAttachment
			@ticket_id = @p1,
			@url = @p2,
			@created_by = @p3,
			@attachment_id = @attachment_id OUTPUT,
			@traceid = @traceid OUTPUT;

		SELECT
			@attachment_id,
			CAST(@traceid AS VARCHAR(100));
	`,
		ticketID,
		fullURL,
		createdBy,
	).Scan(
		&attachmentID,
		&traceID,
	)

	if err != nil {

		// DELETE FILE IF DB FAILS

		os.Remove(filePath)

		return nil,
			fmt.Errorf(
				"failed to add ticket attachment: %w",
				err,
			)
	}

	// =====================================
	// RETURN RESPONSE
	// =====================================

	return &models.Attachment{

		AttachmentID: attachmentID,

		TicketID: &ticketID,

		URL: fullURL,

		CreatedAt: time.Now().UTC(),
	}, nil
}

// AddAttachmentFromBase64 adds an attachment from base64 data
func (s *TicketService) AddAttachmentFromBase64(
	db *sql.DB,
	ticketID int,
	base64Data string,
	fileName string,
	fileType string,
	createdBy int,
) (*models.Attachment, error) {

	// =====================================
	// SAVE IN DATABASE
	// =====================================

	var (
		attachmentID int
		traceID      string
	)

	err := db.QueryRow(`
		DECLARE @attachment_id INT;
		DECLARE @traceid UNIQUEIDENTIFIER;

		EXEC sp_AddTicketAttachmentBase64
			@ticket_id = @p1,
			@base64_data = @p2,
			@file_name = @p3,
			@file_type = @p4,
			@created_by = @p5,
			@attachment_id = @attachment_id OUTPUT,
			@traceid = @traceid OUTPUT;

		SELECT
			@attachment_id,
			CAST(@traceid AS VARCHAR(100));
	`,
		ticketID,
		base64Data,
		fileName,
		fileType,
		createdBy,
	).Scan(
		&attachmentID,
		&traceID,
	)

	if err != nil {
		return nil,
			fmt.Errorf(
				"failed to add ticket attachment: %w",
				err,
			)
	}

	// =====================================
	// RETURN RESPONSE
	// =====================================

	return &models.Attachment{

		AttachmentID: attachmentID,

		TicketID: &ticketID,

		Base64Data: &base64Data,

		FileName: &fileName,

		FileType: &fileType,

		CreatedAt: time.Now().UTC(),
	}, nil
}

func (s *TicketService) AddCommentAttachmentFromBase64(
	db *sql.DB,
	commentID int,
	base64Data string,
	fileName string,
	fileType string,
	createdBy int,
) (*models.Attachment, error) {

	// =====================================
	// OUTPUT VARIABLES
	// =====================================

	var (
		attachmentID int
		traceID      string
	)

	// =====================================
	// EXECUTE STORED PROCEDURE
	// =====================================

	err := db.QueryRow(`

		DECLARE @attachment_id INT;
		DECLARE @traceid UNIQUEIDENTIFIER;

		EXEC sp_AddCommentAttachment
			@comment_id = @p1,
			@url = @p2,
			@base64_data = @p3,
			@file_name = @p4,
			@file_type = @p5,
			@created_by = @p6,
			@attachment_id = @attachment_id OUTPUT,
			@traceid = @traceid OUTPUT;

		SELECT
			@attachment_id,
			CAST(@traceid AS VARCHAR(100));

	`,
		commentID,
		"", // url empty for base64 storage
		base64Data,
		fileName,
		fileType,
		createdBy,
	).Scan(
		&attachmentID,
		&traceID,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to add comment attachment: %w",
				err,
			)
	}

	// =====================================
	// RETURN RESPONSE
	// =====================================

	return &models.Attachment{

		AttachmentID: attachmentID,

		CommentID: &commentID,

		Base64Data: &base64Data,

		FileName: &fileName,

		FileType: &fileType,

		CreatedAt: time.Now().UTC(),
	}, nil
}

// DeleteAttachment deletes an attachment
func (s *TicketService) DeleteAttachment(db *sql.DB, attachmentID int, isCommentAttachment bool) error {
	var err error
	if isCommentAttachment {
		_, err = db.Exec("EXEC sp_DeleteCommentAttachment @attachment_id = ?", attachmentID)
	} else {
		_, err = db.Exec("EXEC sp_DeleteAttachment @attachment_id = ?", attachmentID)
	}

	if err != nil {
		return fmt.Errorf("failed to delete attachment: %w", err)
	}

	return nil
}

func (s *TicketService) GetComments(
	db *sql.DB,
	ticketID int,
	commentType string,
) ([]models.Comment, error) {

	rows, err := db.Query(`

		SELECT
			c.comment_id,
			c.ticket_id,
			c.user_name,
			c.message,
			c.comment_type,
			c.created_at,
			c.traceid,
			c.createdby,
			c.updatedby

		FROM comments c

		WHERE
			c.ticket_id = @p1
			AND c.comment_type = @p2

		ORDER BY
			c.created_at ASC

	`,
		ticketID,
		commentType,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to query comments: %w",
				err,
			)
	}

	defer rows.Close()

	var comments []models.Comment

	for rows.Next() {

		var comment models.Comment

		err := rows.Scan(

			&comment.CommentID,

			&comment.TicketID,

			&comment.UserName,

			&comment.Message,

			&comment.CommentType,

			&comment.CreatedAt,

			&comment.TraceID,

			&comment.CreatedBy,

			&comment.UpdatedBy,
		)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to scan comment: %w",
					err,
				)
		}

		// =====================================
		// GET COMMENT ATTACHMENTS
		// =====================================

		attachments, err :=
			s.GetAttachments(

				db,

				nil,

				&comment.CommentID,

				true,
			)

		if err != nil {

			return nil,
				fmt.Errorf(
					"failed to get comment attachments: %w",
					err,
				)
		}

		comment.Attachments =
			attachments

		comments = append(
			comments,
			comment,
		)
	}

	if err := rows.Err(); err != nil {

		return nil,
			fmt.Errorf(
				"failed to iterate comments: %w",
				err,
			)
	}

	return comments, nil
}

// GetAttachments retrieves attachments for a ticket or comment
func (s *TicketService) GetAttachments(db *sql.DB, ticketID, commentID *int, isCommentAttachment bool) ([]models.Attachment, error) {
	var rows *sql.Rows
	var err error

	if isCommentAttachment && commentID != nil {
		rows, err = db.Query(`
			SELECT
    a.attachment_id,
    a.comment_id,
    a.url,
    a.base64_data,
    a.file_name,
    a.file_type,
    a.created_at
FROM commentattachments a
WHERE a.comment_id = @p1
		`, *commentID)
	} else if ticketID != nil && *ticketID != 0 {
		rows, err = db.Query(`
			SELECT
				a.attachment_id, a.ticket_id, a.url, a.created_at
			FROM attachments a
			WHERE a.ticket_id =  @p1
		`, *ticketID)
	} else {
		return []models.Attachment{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to query attachments: %w", err)
	}
	defer rows.Close()

	var attachments []models.Attachment
	for rows.Next() {
		var attachment models.Attachment
		var url sql.NullString
		var base64Data sql.NullString
		var fileName sql.NullString
		var fileType sql.NullString
		err := rows.Scan(
			&attachment.AttachmentID,
			&attachment.TicketID,
			&attachment.URL,
			&base64Data,
			&fileName,
			&fileType,
			&attachment.CreatedAt,
		)

		if url.Valid {
			attachment.URL = url.String
		}

		if base64Data.Valid {
			attachment.Base64Data = &base64Data.String
		}

		if fileName.Valid {
			attachment.FileName = &fileName.String
		}

		if fileType.Valid {
			attachment.FileType = &fileType.String
		}
		if err != nil {
			return nil, fmt.Errorf("failed to scan attachment: %w", err)
		}
		attachments = append(attachments, attachment)
	}

	return attachments, nil
}

func (s *TicketService) GetSLAMetrics(
	db *sql.DB,
) (*models.SLAMetrics, error) {

	row := db.QueryRow(`

		EXEC sp_GetSLAMetrics

	`)

	var metrics models.SLAMetrics

	err := row.Scan(

		&metrics.AvgFirstResponseHours,

		&metrics.AvgResolutionHours,

		&metrics.SLACompliance,

		&metrics.NoDueDateCount,

		&metrics.OverdueCount,

		&metrics.ClosedFrontlineCount,

		&metrics.ClosedOtherCount,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to get SLA metrics: %w",
				err,
			)
	}

	// Recalculate no due and overdue counts excluding Closed and OnHold tickets.
	var noDueCount int
	var overdueCount int

	err = db.QueryRow(`
		SELECT
			ISNULL(SUM(CASE WHEN due_date IS NULL AND status NOT IN ('Closed', 'OnHold') THEN 1 ELSE 0 END), 0),
			ISNULL(SUM(CASE WHEN due_date < GETDATE() AND status NOT IN ('Closed', 'OnHold') THEN 1 ELSE 0 END), 0)
		FROM tickets
	`).Scan(
		&noDueCount,
		&overdueCount,
	)

	if err == nil {
		metrics.NoDueDateCount = noDueCount
		metrics.OverdueCount = overdueCount
	}

	return &metrics, nil
}

func (s *TicketService) CreateFAQTag(
	db *sql.DB,
	request *models.CreateFAQRequest,
	createdBy int,
) (*models.FAQ, error) {

	var faq models.FAQ

	err := db.QueryRow(

		`
		EXEC sp_CreateFAQTag
			@TicketId = @p1,
			@Tag = @p2,
			@CreatedBy = @p3
		`,

		request.TicketID,
		request.Tag,
		createdBy,
	).Scan(
		&faq.FAQTagID,
	)

	if err != nil {

		return nil,
			fmt.Errorf(
				"failed to create FAQ tag: %w",
				err,
			)
	}

	// Return response

	faq.TicketID = request.TicketID

	faq.Tag = request.Tag

	faq.CreatedBy = &createdBy

	faq.CreatedAt = time.Now().UTC()

	return &faq, nil
}

func (s *TicketService) GetFAQTags(
	db *sql.DB,
	filter *models.FAQFilter,
) ([]models.FAQ, error) {

	rows, err := db.Query(
		`
		EXEC sp_GetFAQTags
			@CompanyId = @p1,
			@ProjectName = @p2,
			@Tag = @p3
		`,
		filter.CompanyID,
		filter.ProjectName,
		filter.Tag,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get FAQ tags: %w", err)
	}
	defer rows.Close()

	var faqs []models.FAQ

	for rows.Next() {

		var faq models.FAQ

		err := rows.Scan(
			&faq.FAQTagID,
			&faq.TicketID,
			&faq.CompanyID,
			&faq.ProjectName,
			&faq.Title,
			&faq.Description,
			&faq.Resolution,
			&faq.Tag,
			&faq.CreatedBy,
			&faq.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan FAQ: %w", err)
		}

		faqs = append(faqs, faq)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return faqs, nil
}
