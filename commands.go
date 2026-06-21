package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func AddProject(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("用法: add-project <ID> <名称> --type <类型> --capacity <容量> --duration <时长>")
	}

	fs := flag.NewFlagSet("add-project", flag.ExitOnError)
	typeStr := fs.String("type", "", "项目类型: 高空/地面/水上/室内")
	capacity := fs.Int("capacity", 0, "每场最多人数")
	duration := fs.Int("duration", 0, "时长分钟")

	if err := fs.Parse(args[2:]); err != nil {
		return err
	}

	id := args[0]
	name := args[1]

	if *typeStr == "" {
		return fmt.Errorf("必须指定 --type")
	}
	if *capacity <= 0 {
		return fmt.Errorf("必须指定 --capacity 且大于0")
	}
	if *duration <= 0 {
		return fmt.Errorf("必须指定 --duration 且大于0")
	}

	projType := ProjectType(*typeStr)
	if !ValidProjectTypes[projType] {
		return fmt.Errorf("项目类型必须是: 高空/地面/水上/室内")
	}

	return Transaction(func(db *Database) error {
		if _, exists := db.GetProjectByID(id); exists {
			return fmt.Errorf("项目ID %s 已存在", id)
		}

		db.Projects = append(db.Projects, Project{
			ID:       id,
			Name:     name,
			Type:     projType,
			Capacity: *capacity,
			Duration: *duration,
		})

		fmt.Printf("项目添加成功: %s %s (%s)\n", id, name, projType)
		return nil
	})
}

func AddCoach(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("用法: add-coach <ID> <姓名> --phone <电话> --certified <资质1,资质2...>")
	}

	fs := flag.NewFlagSet("add-coach", flag.ExitOnError)
	phone := fs.String("phone", "", "联系电话")
	certifiedStr := fs.String("certified", "", "资质类型，多个用/分隔: 高空/地面/水上/室内")

	if err := fs.Parse(args[2:]); err != nil {
		return err
	}

	id := args[0]
	name := args[1]

	if *phone == "" {
		return fmt.Errorf("必须指定 --phone")
	}
	if *certifiedStr == "" {
		return fmt.Errorf("必须指定 --certified")
	}

	var certs []CoachCert
	certParts := strings.Split(*certifiedStr, "/")
	for _, part := range certParts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		cert := CoachCert(part)
		if !ValidCoachCerts[cert] {
			return fmt.Errorf("教练资质必须是: 高空/地面/水上/室内，无效值: %s", part)
		}
		certs = append(certs, cert)
	}

	if len(certs) == 0 {
		return fmt.Errorf("至少指定一个有效资质")
	}

	return Transaction(func(db *Database) error {
		if _, exists := db.GetCoachByID(id); exists {
			return fmt.Errorf("教练ID %s 已存在", id)
		}

		db.Coaches = append(db.Coaches, Coach{
			ID:        id,
			Name:      name,
			Phone:     *phone,
			Certified: certs,
		})

		fmt.Printf("教练添加成功: %s %s (资质: %v)\n", id, name, certs)
		return nil
	})
}

func Book(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("用法: book <项目ID> --group <团体名称> --contact <联系方式> --date <日期> --time <时间> --coach <教练ID>")
	}

	fs := flag.NewFlagSet("book", flag.ExitOnError)
	group := fs.String("group", "", "团体名称")
	contact := fs.String("contact", "", "联系方式")
	date := fs.String("date", "", "日期 YYYY-MM-DD")
	timeStr := fs.String("time", "", "时间 HH:MM")
	coachID := fs.String("coach", "", "教练ID")

	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	projectID := args[0]

	if *group == "" || *contact == "" || *date == "" || *timeStr == "" || *coachID == "" {
		return fmt.Errorf("必须指定所有参数: --group, --contact, --date, --time, --coach")
	}

	if _, err := time.Parse("2006-01-02", *date); err != nil {
		return fmt.Errorf("日期格式错误，应为 YYYY-MM-DD")
	}
	if _, err := time.Parse("15:04", *timeStr); err != nil {
		return fmt.Errorf("时间格式错误，应为 HH:MM")
	}

	return Transaction(func(db *Database) error {
		project, exists := db.GetProjectByID(projectID)
		if !exists {
			return fmt.Errorf("项目 %s 不存在", projectID)
		}

		coach, exists := db.GetCoachByID(*coachID)
		if !exists {
			return fmt.Errorf("教练 %s 不存在", *coachID)
		}

		if !coach.HasCoachCert(project.Type) {
			return fmt.Errorf("教练 %s 没有 %s 项目的资质", coach.Name, project.Type)
		}

		if db.CheckProjectConflict(projectID, *date, *timeStr, project.Duration) {
			return fmt.Errorf("项目 %s 在 %s %s 已有预约（时间冲突）", project.Name, *date, *timeStr)
		}

		if db.CheckCoachConflict(*coachID, *date, *timeStr, project.Duration) {
			return fmt.Errorf("教练 %s 在 %s %s 已有排班（时间冲突）", coach.Name, *date, *timeStr)
		}

		bookingID := fmt.Sprintf("B%d", time.Now().UnixNano())
		db.Bookings = append(db.Bookings, Booking{
			ID:        bookingID,
			ProjectID: projectID,
			Group:     *group,
			Contact:   *contact,
			Date:      *date,
			Time:      *timeStr,
			CoachID:   *coachID,
			CreatedAt: time.Now(),
		})

		fmt.Printf("预约成功: %s\n", bookingID)
		fmt.Printf("  项目: %s (%s)\n", project.Name, project.Type)
		fmt.Printf("  团体: %s\n", *group)
		fmt.Printf("  时间: %s %s\n", *date, *timeStr)
		fmt.Printf("  教练: %s\n", coach.Name)
		return nil
	})
}

func MonthlyReport(args []string) error {
	fs := flag.NewFlagSet("monthly", flag.ExitOnError)
	month := fs.String("month", "", "月份 YYYY-MM")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *month == "" {
		return fmt.Errorf("必须指定 --month YYYY-MM")
	}

	if _, err := time.Parse("2006-01", *month); err != nil {
		return fmt.Errorf("月份格式错误，应为 YYYY-MM")
	}

	db, err := LoadDatabase()
	if err != nil {
		return err
	}

	typeCount := make(map[ProjectType]int)
	typeCount[TypeHighAltitude] = 0
	typeCount[TypeGround] = 0
	typeCount[TypeWater] = 0
	typeCount[TypeIndoor] = 0

	for _, booking := range db.Bookings {
		if strings.HasPrefix(booking.Date, *month) {
			project, exists := db.GetProjectByID(booking.ProjectID)
			if exists {
				typeCount[project.Type]++
			}
		}
	}

	fmt.Printf("=== %s 月度预约统计 ===\n", *month)
	fmt.Println("项目类型 | 预约次数")
	fmt.Println("---------|---------")
	fmt.Printf("  高空   | %d\n", typeCount[TypeHighAltitude])
	fmt.Printf("  地面   | %d\n", typeCount[TypeGround])
	fmt.Printf("  水上   | %d\n", typeCount[TypeWater])
	fmt.Printf("  室内   | %d\n", typeCount[TypeIndoor])

	total := 0
	for _, v := range typeCount {
		total += v
	}
	fmt.Printf("  合计   | %d\n", total)

	return nil
}

func CoachSchedule(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: coach-schedule <教练ID> --date <日期>")
	}

	fs := flag.NewFlagSet("coach-schedule", flag.ExitOnError)
	date := fs.String("date", "", "日期 YYYY-MM-DD")

	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	coachID := args[0]

	if *date == "" {
		return fmt.Errorf("必须指定 --date YYYY-MM-DD")
	}

	if _, err := time.Parse("2006-01-02", *date); err != nil {
		return fmt.Errorf("日期格式错误，应为 YYYY-MM-DD")
	}

	db, err := LoadDatabase()
	if err != nil {
		return err
	}

	coach, exists := db.GetCoachByID(coachID)
	if !exists {
		return fmt.Errorf("教练 %s 不存在", coachID)
	}

	var schedules []Booking
	for _, booking := range db.Bookings {
		if booking.CoachID == coachID && booking.Date == *date {
			schedules = append(schedules, booking)
		}
	}

	sort.Slice(schedules, func(i, j int) bool {
		return schedules[i].Time < schedules[j].Time
	})

	fmt.Printf("=== %s %s 排班表 ===\n", coach.Name, *date)
	if len(schedules) == 0 {
		fmt.Println("今日无排班")
		return nil
	}

	fmt.Println("时间   | 项目       | 团体")
	fmt.Println("-------|------------|--------")
	for _, s := range schedules {
		project, _ := db.GetProjectByID(s.ProjectID)
		endTime := addMinutes(s.Time, project.Duration)
		fmt.Printf("%s-%s | %-10s | %s\n", s.Time, endTime, project.Name, s.Group)
	}

	return nil
}

func addMinutes(timeStr string, minutes int) string {
	t, _ := time.Parse("15:04", timeStr)
	t = t.Add(time.Duration(minutes) * time.Minute)
	return t.Format("15:04")
}

func PrintUsage() {
	fmt.Println("户外拓展训练基地预约管理系统")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  " + os.Args[0] + " <命令> [参数...]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add-project    添加项目")
	fmt.Println("  add-coach      添加教练")
	fmt.Println("  book           预约项目")
	fmt.Println("  monthly        月度统计")
	fmt.Println("  coach-schedule 教练排班")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  " + os.Args[0] + " add-project P001 高空绳索 --type 高空 --capacity 12 --duration 90")
	fmt.Println("  " + os.Args[0] + " add-coach C001 李教练 --phone 138xxxx --certified 高空/地面")
	fmt.Println("  " + os.Args[0] + " book P001 --group 某企业团建 --contact 138xxxx --date 2024-03-20 --time 09:00 --coach C001")
	fmt.Println("  " + os.Args[0] + " monthly --month 2024-03")
	fmt.Println("  " + os.Args[0] + " coach-schedule C001 --date 2024-03-20")
}
