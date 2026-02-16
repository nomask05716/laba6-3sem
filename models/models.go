package models

import (
    "database/sql"
    "time"
)
// MilitaryUnit - воинская часть
type MilitaryUnit struct {
    ID          int            `json:"id"`
    Code        string         `json:"code"`
    Name        string         `json:"name"`
    Type        string         `json:"type"`
    Location    string         `json:"location"`
    CommanderID sql.NullInt64  `json:"commander_id"`
    CreatedAt   time.Time      `json:"created_at"`
}
// Personnel - военнослужащий
type Personnel struct {
    ID               int            `json:"id"`
    MilitaryID       string         `json:"military_id"`
    LastName         string         `json:"last_name"`
    FirstName        string         `json:"first_name"`
    MiddleName       sql.NullString `json:"middle_name"`
    BirthDate        time.Time      `json:"birth_date"`
    Rank             string         `json:"rank"`
    Position         string         `json:"position"`
    UnitID           sql.NullInt64  `json:"unit_id"`
    ServiceStartDate time.Time      `json:"service_start_date"`
    Salary           sql.NullFloat64 `json:"salary"`
    IsActive         bool           `json:"is_active"`
    CreatedAt        time.Time      `json:"created_at"`
}
// Award - награда
type Award struct {
    ID               int            `json:"id"`
    PersonnelID      int            `json:"personnel_id"`
    Name             string         `json:"name"`
    Date             time.Time      `json:"date"`
    IssuingAuthority sql.NullString `json:"issuing_authority"`
    CreatedAt        time.Time      `json:"created_at"`
}
// Speciality - специальность
type Speciality struct {
    ID                int            `json:"id"`
    Code              string         `json:"code"`
    Name              string         `json:"name"`
    Category          string         `json:"category"`
    RequiredEducation sql.NullString `json:"required_education"`
}
// ServiceTransfer - служебное перемещение
type ServiceTransfer struct {
    ID          int            `json:"id"`
    PersonnelID int            `json:"personnel_id"`
    FromUnitID  sql.NullInt64  `json:"from_unit_id"`
    ToUnitID    int            `json:"to_unit_id"`
    Date        time.Time      `json:"date"`
    Reason      sql.NullString `json:"reason"`
    CreatedAt   time.Time      `json:"created_at"`
}