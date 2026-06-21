package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		PrintUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "add-project":
		err = AddProject(args)
	case "add-coach":
		err = AddCoach(args)
	case "book":
		err = Book(args)
	case "monthly":
		err = MonthlyReport(args)
	case "coach-schedule":
		err = CoachSchedule(args)
	case "-h", "--help", "help":
		PrintUsage()
		return
	default:
		fmt.Printf("未知命令: %s\n", cmd)
		PrintUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}
}
