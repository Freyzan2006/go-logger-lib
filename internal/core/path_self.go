package core

import (
	"os"
	"strings"
)

type PathSelf interface {
	GetCurrentDictName() string
}

type pathSelf struct {}

func NewPathSelf() *pathSelf {
	return &pathSelf{}
}

func (p *pathSelf) GetCurrentDictName() string {
	dir, err := os.Getwd()
	if err != nil {
		panic("Не могу найти текущею папку")
	}
	dirName := strings.Split(dir, "/")
	dirLen := len(dirName) - 1
	result := dirName[dirLen];
	
	return result;
}

