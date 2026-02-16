package main

import (
    "bufio"
    "database/sql"
    "fmt"
    "log"
    "os"
    "six_laba/database"
    "six_laba/models"
    "strconv"
    "strings"
    "text/tabwriter"
    "time"
)

func main() {
    fmt.Println("СИСТЕМА УЧЕТА ВОЕННЫХ КАДРОВ")
    fmt.Println("Подключение к базе данных sixlaba...")
    
    db, err := database.Connect()
    if err != nil {
        log.Fatalf("Ошибка подключения: %v", err)
    }
    defer db.Close()
    
    fmt.Println("Успешное подключение к базе данных")
    fmt.Println()
    showMenu(db)
}

func readString(prompt string) string {
    fmt.Print(prompt)
    reader := bufio.NewReader(os.Stdin)
    bytes, err := reader.ReadBytes('\n')
    if err != nil {
        return ""
    }
    if len(bytes) > 0 && bytes[len(bytes)-1] == '\n' {
        bytes = bytes[:len(bytes)-1]
    }
    if len(bytes) > 0 && bytes[len(bytes)-1] == '\r' {
        bytes = bytes[:len(bytes)-1]
    }
    return string(bytes)
}

func readInt(prompt string) int64 {
    for {
        str := readString(prompt)
        val, err := strconv.ParseInt(str, 10, 64)
        if err == nil {
            return val
        }
        fmt.Println("Ошибка: введите число")
    }
}

func cleanString(s string) string {
    return strings.Map(func(r rune) rune {
        if r < 32 || r == 127 {
            return -1
        }
        return r
    }, s)
}

func showMenu(db *database.Database) {
    for {
        fmt.Println("\nМЕНЮ УПРАВЛЕНИЯ БАЗОЙ ДАННЫХ")
        fmt.Println("1. Показать всех военнослужащих")
        fmt.Println("2. Статистика по воинским частям")
        fmt.Println("3. Найти по званию")
        fmt.Println("4. Награды за последние 2 года")
        fmt.Println("5. История перемещений")
        fmt.Println("6. Военнослужащие части")
        fmt.Println("7. Специальности категории")
        fmt.Println("8. Наиболее награжденные")
        fmt.Println("9. Все воинские части")
        fmt.Println("10. Добавить военнослужащего")
        fmt.Println("0. Выход")
        
        choice := readInt("Выберите пункт: ")
        
        switch int(choice) {
        case 1:
            showAllPersonnel(db)
        case 2:
            showStatistics(db)
        case 3:
            searchByRank(db)
        case 4:
            showRecentAwards(db)
        case 5:
            showTransfers(db)
        case 6:
            showUnitPersonnel(db)
        case 7:
            showSpecialities(db)
        case 8:
            showAwardedPersonnel(db)
        case 9:
            showAllUnits(db)
        case 10:
            addPersonnel(db)
        case 0:
            fmt.Println("Выход из программы")
            return
        default:
            fmt.Println("Неверный выбор")
        }
    }
}

func showAllPersonnel(db *database.Database) {
    fmt.Println("\nВСЕ АКТИВНЫЕ ВОЕННОСЛУЖАЩИЕ")
    personnel, err := db.GetAllPersonnel()
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "ID\tВоен. ID\tФамилия\tИмя\tЗвание\tДолжность\tЧасть")
    
    for _, p := range personnel {
        unitInfo := "-"
        if p.UnitID.Valid {
            unitInfo = fmt.Sprintf("%d", p.UnitID.Int64)
        }
        
        fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
            p.ID, p.MilitaryID, p.LastName, p.FirstName,
            p.Rank, p.Position, unitInfo)
    }
    w.Flush()
    fmt.Printf("\nВсего: %d человек\n", len(personnel))
}

func showStatistics(db *database.Database) {
    fmt.Println("\nСТАТИСТИКА ПО ЧАСТЯМ")
    stats, err := db.GetUnitsStatistics()
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "Название части\tТип\tКол-во\tСр.зарплата")
    
    totalCount := 0
    for _, s := range stats {
        fmt.Fprintf(w, "%s\t%s\t%d\t%.2f\n",
            s.UnitName, s.Type, s.Count, s.AvgSalary)
        totalCount += s.Count
    }
    w.Flush()
    fmt.Printf("\nВсего военнослужащих: %d\n", totalCount)
}

func searchByRank(db *database.Database) {
    rank := readString("\nВведите звание для поиска: ")
    
    personnel, err := db.GetPersonnelByRank(rank)
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    if len(personnel) == 0 {
        fmt.Println("Не найдено")
        return
    }
    
    for _, p := range personnel {
        fmt.Printf("- %s %s: %s\n", p.LastName, p.FirstName, p.Position)
    }
    fmt.Printf("Найдено: %d\n", len(personnel))
}

func showRecentAwards(db *database.Database) {
    endDate := time.Now()
    startDate := endDate.AddDate(-2, 0, 0)
    
    fmt.Printf("\nНАГРАДЫ ЗА %s - %s\n",
        startDate.Format("2006"), endDate.Format("2006"))
    
    awards, err := db.GetAwardsByDateRange(startDate, endDate)
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    if len(awards) == 0 {
        fmt.Println("Наград нет")
        return
    }
    
    for _, a := range awards {
        fmt.Printf("- %s: %s (%s)\n",
            a.Date.Format("02.01.2006"), a.AwardName, a.Person)
    }
    fmt.Printf("Всего: %d наград\n", len(awards))
}

func showTransfers(db *database.Database) {
    id := readInt("\nВведите ID военнослужащего: ")
    
    fmt.Printf("\nИСТОРИЯ ПЕРЕМЕЩЕНИЙ ID=%d\n", id)
    
    transfers, err := db.GetTransfersByPersonnelID(int(id))
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    if len(transfers) == 0 {
        fmt.Println("Перемещений нет")
        return
    }
    
    for _, t := range transfers {
        fromUnit := "новое назначение"
        if t.FromUnit != "" {
            fromUnit = t.FromUnit
        }
        fmt.Printf("- %s: %s → %s (%s)\n",
            t.Date.Format("02.01.2006"), fromUnit, t.ToUnit, t.Reason)
    }
}

func showUnitPersonnel(db *database.Database) {
    unitID := readInt("\nВведите ID части: ")
    
    fmt.Printf("\nВОЕННОСЛУЖАЩИЕ ЧАСТИ ID=%d\n", unitID)
    
    personnel, err := db.GetPersonnelByUnitID(int(unitID))
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    if len(personnel) == 0 {
        fmt.Println("В части нет военнослужащих")
        return
    }
    
    for _, p := range personnel {
        fmt.Printf("- %s %s: %s, %s\n",
            p.LastName, p.FirstName, p.Rank, p.Position)
    }
    fmt.Printf("Всего: %d человек\n", len(personnel))
}

func showSpecialities(db *database.Database) {
    category := readString("\nВведите категорию: ")
    
    fmt.Printf("\nСПЕЦИАЛЬНОСТИ КАТЕГОРИИ '%s'\n", category)
    
    specialities, err := db.GetSpecialitiesByCategory(category)
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    if len(specialities) == 0 {
        fmt.Println("Не найдено")
        return
    }
    
    for _, s := range specialities {
        fmt.Printf("- %s (код: %s)\n", s.Name, s.Code)
    }
}

func showAwardedPersonnel(db *database.Database) {
    minAwards := readInt("\nМинимальное количество наград: ")
    
    fmt.Printf("\nВОЕННОСЛУЖАЩИЕ С %d+ НАГРАДАМИ\n", minAwards)
    
    result, err := db.GetPersonnelWithAwards(int(minAwards))
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    if len(result) == 0 {
        fmt.Println("Не найдено")
        return
    }
    
    for _, r := range result {
        fmt.Printf("- %s: %d наград\n", r.Person, r.AwardCount)
    }
}

func showAllUnits(db *database.Database) {
    fmt.Println("\nВСЕ ВОИНСКИЕ ЧАСТИ")
    
    units, err := db.GetAllUnits()
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    
    for _, u := range units {
        fmt.Printf("- %s (%s), %s\n", u.Name, u.Type, u.Location)
    }
    fmt.Printf("Всего: %d частей\n", len(units))
}

func addPersonnel(db *database.Database) {
    fmt.Println("\nДОБАВЛЕНИЕ НОВОГО ВОЕННОСЛУЖАЩЕГО")
    
    var p models.Personnel
    
    p.MilitaryID = cleanString(readString("Военный ID: "))
    p.LastName = cleanString(readString("Фамилия: "))
    p.FirstName = cleanString(readString("Имя: "))
    
    middleName := cleanString(readString("Отчество (или -): "))
    if middleName != "-" && middleName != "" {
        p.MiddleName = sql.NullString{String: middleName, Valid: true}
    } else {
        p.MiddleName = sql.NullString{Valid: false}
    }
    
    birthDateStr := readString("Дата рождения (ГГГГ-ММ-ДД): ")
    birthDate, err := time.Parse("2006-01-02", birthDateStr)
    if err != nil {
        log.Printf("Ошибка формата даты, используется текущая: %v", err)
        p.BirthDate = time.Now()
    } else {
        p.BirthDate = birthDate
    }
    
    p.Rank = cleanString(readString("Звание: "))
    p.Position = cleanString(readString("Должность: "))
    
    unitIDStr := readString("ID части (0 если нет): ")
    unitID, _ := strconv.ParseInt(unitIDStr, 10, 64)
    if unitID > 0 {
        p.UnitID = sql.NullInt64{Int64: unitID, Valid: true}
    } else {
        p.UnitID = sql.NullInt64{Valid: false}
    }
    
    p.ServiceStartDate = time.Now()
    p.IsActive = true
    
    id, err := db.AddPersonnel(p)
    if err != nil {
        log.Printf("Ошибка: %v", err)
        return
    }
    fmt.Printf("Добавлен с ID: %d\n", id)
}