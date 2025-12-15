package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/dihedron/autohibernate/processes"
)

func main() {

	defer cleanup()

	processes, err := processes.ListProcesses(processes.WithPID(), processes.WithCommandLine())
	if err != nil {
		panic(fmt.Sprintf("Cannot list processes: %v", err))
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tPATH\tCMDLINE")
	fmt.Fprintln(w, "----\t----\t-------")
	for _, process := range processes {
		//fmt.Println(process)
		fmt.Fprintf(w, "%s\t%s\t%v\n", process.Name, process.Path, process.CommandLine)
	}
	w.Flush()

	// // 1. Read all entries in the /proc directory
	// // entries, err := os.ReadDir("/proc")
	// // if err != nil {
	// // 	panic(fmt.Sprintf("Cannot read /proc: %v", err))
	// // }

	// // Setup a tabwriter for clean column output
	// w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	// fmt.Fprintln(w, "PID\tNAME")
	// fmt.Fprintln(w, "---\t----")

	// for _, entry := range entries {
	// 	// 2. Filter: We only care about directories named with numbers
	// 	if !entry.IsDir() {
	// 		continue
	// 	}

	// 	// Try to parse the name as an integer to confirm it is a PID
	// 	pid, err := strconv.Atoi(entry.Name())
	// 	if err != nil {
	// 		continue // Skip non-numeric directories like /proc/sys or /proc/net
	// 	}

	// 	// 3. Read the process name
	// 	// We read /proc/[pid]/comm which contains the command name.
	// 	// Note: We ignore errors here because a process might terminate
	// 	// between the time we list the directory and the time we try to read the file.
	// 	path := filepath.Join("/proc", entry.Name(), "comm")
	// 	nameBytes, err := os.ReadFile(path)
	// 	if err != nil {
	// 		continue
	// 	}

	// 	// Trim the newline character that usually ends the file
	// 	name := strings.TrimSpace(string(nameBytes))

	// 	fmt.Fprintf(w, "%d\t%s\n", pid, name)
	// }

	// w.Flush()
}
