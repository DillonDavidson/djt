package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type SubtitleType int

const (
	SRT SubtitleType = iota
	ASS
)

func shiftCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("expected a subtitle file extension")
	}

	switch args[0] {
	case "srt":
		return shift(SRT)
	case "ass":
		return shift(ASS)
	default:
		return fmt.Errorf("'%s' is not a valid extension", args[0])
	}
}

func shift(subType SubtitleType) error {
	delta, err := readShiftAmount()
	if err != nil {
		return err
	}

	files, err := findFiles(enumToString(subType))
	if err != nil {
		return err
	}

	for _, file := range files {
		if err := shiftSubtitleFile(file, subType, delta, delta); err != nil {
			return err
		}
	}

	return nil
}

func enumToString(subType SubtitleType) string {
	switch subType {
	case ASS:
		return ".ass"
	case SRT:
		return ".srt"
	default:
		return ""
	}
}

func shiftSubtitleFile(name string, subType SubtitleType, startDelta, endDelta float32) error {
	in, err := os.Open(name)
	if err != nil {
		return err
	}

	tempName := name + ".temp"

	out, err := os.Create(tempName)
	if err != nil {
		in.Close()
		return err
	}

	shiftErr := shiftLines(in, out, subType, startDelta, endDelta)
	in.Close()
	if closeErr := out.Close(); shiftErr == nil {
		shiftErr = closeErr
	}
	if shiftErr != nil {
		os.Remove(tempName)
		return shiftErr
	}

	if err := os.Remove(name); err != nil {
		os.Remove(tempName)
		return err
	}

	return os.Rename(tempName, name)
}

func shiftLines(in *os.File, out *os.File, subType SubtitleType, startDelta, endDelta float32) error {
	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(out)

	for scanner.Scan() {
		line := strings.ReplaceAll(scanner.Text(), "\r", "")

		var err error

		switch subType {
		case ASS:
			err = processASSLine(line, writer, startDelta, endDelta)
		case SRT:
			err = processSRTLine(line, writer, startDelta, endDelta)
		default:
			return errors.New("unsupported extension")
		}

		if err != nil {
			return err
		}
	}

	if err := writer.Flush(); err != nil {
		return err
	}
	return scanner.Err()
}

func readShiftAmount() (float32, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("enter the number of seconds to shift: ")

	text, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	text = strings.TrimSpace(text)

	val, err := strconv.ParseFloat(text, 32)
	if err != nil {
		return 0, err
	}

	return float32(val), nil
}
