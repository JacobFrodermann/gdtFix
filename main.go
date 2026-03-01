package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/spiretechnology/go-watchdir/v2"
)

var (
	Procedures map[string]string = map[string]string{
		"ERGO01": "Ergometrie",
		"EKG01":  "EKG",
		"LUFU00": "Lugenfunktion",
		"EKG04":  "Langzeit-EKG",
		"BDM01":  "Langzeit-Blutdruckmessung",
	}

	GDT_date      = "0176200"
	GDT_procedure = []string{"0148402", "0158402"}
	GDT_summary   = "0246304"

	s Params
)

type Params struct {
	InputDir     string `required:"true"`
	OutputDir    string `required:"true"`
	PollInterval int    `required:"false" default:"10"`
}

func main() {

	err := envconfig.Process("gdtFix", &s)
	if err != nil {
		panic(err)
	}

	wd := watchdir.New(os.DirFS(s.InputDir))

	ch := make(chan watchdir.Event)

	go watchdir.Watch(context.Background(), wd, time.Second*time.Duration(s.PollInterval), ch)

	for e := range ch {
		switch e.Type {
		case watchdir.FileAdded:
			process(e)
		}
	}
}

func process(event watchdir.Event) {
	fmt.Println("Found file " + event.File)
	lines, err := readLines(fmt.Sprintf("%s/%s", s.InputDir, event.File))
	if err != nil {
		panic(errors.Join(errors.New("Fehler datei lesen")))
	}

	var lineWithDate string

	for _, line := range lines {
		if strings.HasPrefix(line, GDT_date) {
			lineWithDate = strings.TrimPrefix(line, GDT_date)
			break
		}
	}

	if lineWithDate == "" {
		fmt.Println("ERROR kein Datum in GDT")
		write(&lines, event.File)
		return
	}

	day := strings.TrimPrefix(lineWithDate[:2], "0")
	month := strings.TrimPrefix(lineWithDate[2:4], "0")
	year := lineWithDate[4:]

	date := fmt.Sprintf("%s.%s.%s", day, month, year)

	var lineWithProcedure string

	for _, line := range lines {
		for _, pref := range GDT_procedure {
			if strings.HasPrefix(line, pref) {
				lineWithProcedure = strings.TrimPrefix(line, pref)
				break
			}
		}
	}

	if lineWithProcedure == "" {
		fmt.Println("ERROR Keine Behadlung in GDT")
		write(&lines, event.File)
		return
	}

	clearName, ok := Procedures[lineWithProcedure]
	if !ok {
		fmt.Println("ERROR Unbekannte Behandlung " + lineWithProcedure)
		write(&lines, event.File)
		return
	}

	fmt.Println(clearName)

	var indexOfSummary int
	for i, line := range lines {
		if strings.HasPrefix(line, GDT_summary) {
			indexOfSummary = i
		}
	}

	lines[indexOfSummary] = fmt.Sprintf("%s%s von %s", GDT_summary, clearName, date)

	err = write(&lines, event.File)
	if err != nil {
		panic(err)
	}
}

func write(lines *[]string, file string) error {
	f, err := os.Create(s.OutputDir + "/" + file)
	if err != nil {
		return errors.Join(errors.New("Failed create New file"), err)
	}

	for _, line := range *lines {
		_, err := f.WriteString(line + "\n")
		if err != nil {
			return errors.Join(errors.New("Writing new file"), err)
		}
	}

	return nil
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}
