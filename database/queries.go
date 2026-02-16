package database

import (
    "database/sql"
    "fmt"
    "six_laba/models"
    "time"
    _ "github.com/lib/pq"
)

type Database struct {
    db *sql.DB
}

func Connect() (*Database, error) {
    connStr := "host=localhost port=5432 user=raw_x86 password=root dbname=sixlaba sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, fmt.Errorf("ошибка подключения: %v", err)
    }
    
    _, err = db.Exec("SET client_encoding TO 'UTF8'")
    if err != nil {
        return nil, fmt.Errorf("ошибка установки кодировки: %v", err)
    }
    
    if err = db.Ping(); err != nil {
        return nil, fmt.Errorf("ошибка проверки соединения: %v", err)
    }
    
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)
    return &Database{db: db}, nil
}

func (d *Database) Close() {
    if d.db != nil {
        d.db.Close()
    }
}

func (d *Database) GetAllPersonnel() ([]models.Personnel, error) {
    query := `
        SELECT personnel_id, military_id, last_name, first_name, 
               middle_name, birth_date, rank, position, unit_id,
               service_start_date, salary, 
               is_active, created_at
        FROM personnel
        WHERE is_active = true
        ORDER BY last_name, first_name
    `
    rows, err := d.db.Query(query)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var result []models.Personnel
    for rows.Next() {
        var p models.Personnel
        err := rows.Scan(
            &p.ID, &p.MilitaryID, &p.LastName, &p.FirstName,
            &p.MiddleName, &p.BirthDate, &p.Rank, &p.Position, &p.UnitID,
            &p.ServiceStartDate, &p.Salary,
            &p.IsActive, &p.CreatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        result = append(result, p)
    }
    return result, nil
}

func (d *Database) GetPersonnelByRank(rank string) ([]models.Personnel, error) {
    query := `
        SELECT personnel_id, military_id, last_name, first_name, 
               middle_name, birth_date, rank, position, unit_id,
               service_start_date, salary, 
               is_active, created_at
        FROM personnel
        WHERE rank = $1 AND is_active = true
        ORDER BY last_name
    `
    rows, err := d.db.Query(query, rank)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var result []models.Personnel
    for rows.Next() {
        var p models.Personnel
        err := rows.Scan(
            &p.ID, &p.MilitaryID, &p.LastName, &p.FirstName,
            &p.MiddleName, &p.BirthDate, &p.Rank, &p.Position, &p.UnitID,
            &p.ServiceStartDate, &p.Salary,
            &p.IsActive, &p.CreatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        result = append(result, p)
    }
    return result, nil
}

func (d *Database) GetUnitsStatistics() ([]struct {
    UnitName  string  `json:"unit_name"`
    Type      string  `json:"type"`
    Count     int     `json:"count"`
    AvgSalary float64 `json:"avg_salary"`
}, error) {
    query := `
        SELECT 
            u.unit_name,
            u.unit_type,
            COUNT(p.personnel_id) as personnel_count,
            COALESCE(AVG(p.salary), 0) as avg_salary
        FROM military_units u
        LEFT JOIN personnel p ON u.unit_id = p.unit_id AND p.is_active = true
        GROUP BY u.unit_id, u.unit_name, u.unit_type
        HAVING COUNT(p.personnel_id) >= 0
        ORDER BY personnel_count DESC
    `
    rows, err := d.db.Query(query)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var stats []struct {
        UnitName  string  `json:"unit_name"`
        Type      string  `json:"type"`
        Count     int     `json:"count"`
        AvgSalary float64 `json:"avg_salary"`
    }
    for rows.Next() {
        var s struct {
            UnitName  string  `json:"unit_name"`
            Type      string  `json:"type"`
            Count     int     `json:"count"`
            AvgSalary float64 `json:"avg_salary"`
        }
        err := rows.Scan(&s.UnitName, &s.Type, &s.Count, &s.AvgSalary)
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        stats = append(stats, s)
    }
    return stats, nil
}

func (d *Database) GetAwardsByDateRange(startDate, endDate time.Time) ([]struct {
    AwardName string    `json:"award_name"`
    Date      time.Time `json:"date"`
    Person    string    `json:"person"`
    Rank      string    `json:"rank"`
}, error) {
    query := `
        SELECT a.award_name, a.award_date,
               p.last_name || ' ' || p.first_name as person,
               p.rank
        FROM awards a
        JOIN personnel p ON a.personnel_id = p.personnel_id
        WHERE a.award_date BETWEEN $1 AND $2
        ORDER BY a.award_date DESC
    `
    rows, err := d.db.Query(query, startDate, endDate)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var awards []struct {
        AwardName string    `json:"award_name"`
        Date      time.Time `json:"date"`
        Person    string    `json:"person"`
        Rank      string    `json:"rank"`
    }
    for rows.Next() {
        var a struct {
            AwardName string    `json:"award_name"`
            Date      time.Time `json:"date"`
            Person    string    `json:"person"`
            Rank      string    `json:"rank"`
        }
        err := rows.Scan(&a.AwardName, &a.Date, &a.Person, &a.Rank)
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        awards = append(awards, a)
    }
    return awards, nil
}

func (d *Database) GetAllUnits() ([]models.MilitaryUnit, error) {
    query := `
        SELECT unit_id, unit_code, unit_name, unit_type, 
               location, commander_id, created_at
        FROM military_units
        ORDER BY unit_name
    `
    rows, err := d.db.Query(query)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var units []models.MilitaryUnit
    for rows.Next() {
        var u models.MilitaryUnit
        err := rows.Scan(
            &u.ID, &u.Code, &u.Name, &u.Type,
            &u.Location, &u.CommanderID, &u.CreatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        units = append(units, u)
    }
    return units, nil
}

func (d *Database) GetTransfersByPersonnelID(personnelID int) ([]struct {
    FromUnit string    `json:"from_unit"`
    ToUnit   string    `json:"to_unit"`
    Date     time.Time `json:"date"`
    Reason   string    `json:"reason"`
}, error) {
    query := `
        SELECT 
            fu.unit_name as from_unit,
            tu.unit_name as to_unit,
            st.transfer_date,
            st.transfer_reason
        FROM service_transfers st
        LEFT JOIN military_units fu ON st.from_unit_id = fu.unit_id
        JOIN military_units tu ON st.to_unit_id = tu.unit_id
        WHERE st.personnel_id = $1
        ORDER BY st.transfer_date DESC
    `
    rows, err := d.db.Query(query, personnelID)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var transfers []struct {
        FromUnit string    `json:"from_unit"`
        ToUnit   string    `json:"to_unit"`
        Date     time.Time `json:"date"`
        Reason   string    `json:"reason"`
    }
    for rows.Next() {
        var t struct {
            FromUnit string    `json:"from_unit"`
            ToUnit   string    `json:"to_unit"`
            Date     time.Time `json:"date"`
            Reason   string    `json:"reason"`
        }
        var reason sql.NullString
        err := rows.Scan(&t.FromUnit, &t.ToUnit, &t.Date, &reason)
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        t.Reason = "-"
        if reason.Valid {
            t.Reason = reason.String
        }
        transfers = append(transfers, t)
    }
    return transfers, nil
}

func (d *Database) GetPersonnelByUnitID(unitID int) ([]models.Personnel, error) {
    query := `
        SELECT personnel_id, military_id, last_name, first_name, 
               middle_name, birth_date, rank, position, unit_id,
               service_start_date, salary, 
               is_active, created_at
        FROM personnel
        WHERE unit_id = $1 AND is_active = true
        ORDER BY rank, last_name
    `
    rows, err := d.db.Query(query, unitID)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var personnel []models.Personnel
    for rows.Next() {
        var p models.Personnel
        err := rows.Scan(
            &p.ID, &p.MilitaryID, &p.LastName, &p.FirstName,
            &p.MiddleName, &p.BirthDate, &p.Rank, &p.Position, &p.UnitID,
            &p.ServiceStartDate, &p.Salary,
            &p.IsActive, &p.CreatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        personnel = append(personnel, p)
    }
    return personnel, nil
}

func (d *Database) AddPersonnel(p models.Personnel) (int, error) {
    query := `
        INSERT INTO personnel (
            military_id, last_name, first_name, middle_name,
            birth_date, rank, position, unit_id,
            service_start_date, is_active
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        RETURNING personnel_id
    `
    
    var id int
    err := d.db.QueryRow(query,
        p.MilitaryID, 
        p.LastName, 
        p.FirstName, 
        p.MiddleName,
        p.BirthDate, 
        p.Rank, 
        p.Position, 
        p.UnitID,
        p.ServiceStartDate, 
        p.IsActive,
    ).Scan(&id)
    
    if err != nil {
        return 0, fmt.Errorf("ошибка вставки: %v", err)
    }
    return id, nil
}

func (d *Database) GetSpecialitiesByCategory(category string) ([]models.Speciality, error) {
    query := `
        SELECT speciality_id, speciality_code, speciality_name,
               category, required_education
        FROM specialities
        WHERE category = $1
        ORDER BY speciality_name
    `
    rows, err := d.db.Query(query, category)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var specialities []models.Speciality
    for rows.Next() {
        var s models.Speciality
        err := rows.Scan(
            &s.ID, &s.Code, &s.Name,
            &s.Category, &s.RequiredEducation,
        )
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        specialities = append(specialities, s)
    }
    return specialities, nil
}

func (d *Database) GetPersonnelWithAwards(minAwards int) ([]struct {
    Person     string `json:"person"`
    Rank       string `json:"rank"`
    AwardCount int    `json:"award_count"`
}, error) {
    query := `
        SELECT 
            p.last_name || ' ' || p.first_name as person,
            p.rank,
            COUNT(a.award_id) as award_count
        FROM personnel p
        LEFT JOIN awards a ON p.personnel_id = a.personnel_id
        WHERE p.is_active = true
        GROUP BY p.personnel_id, p.last_name, p.first_name, p.rank
        HAVING COUNT(a.award_id) >= $1
        ORDER BY award_count DESC
    `
    rows, err := d.db.Query(query, minAwards)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса: %v", err)
    }
    defer rows.Close()
    
    var result []struct {
        Person     string `json:"person"`
        Rank       string `json:"rank"`
        AwardCount int    `json:"award_count"`
    }
    for rows.Next() {
        var r struct {
            Person     string `json:"person"`
            Rank       string `json:"rank"`
            AwardCount int    `json:"award_count"`
        }
        err := rows.Scan(&r.Person, &r.Rank, &r.AwardCount)
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования: %v", err)
        }
        result = append(result, r)
    }
    return result, nil
}