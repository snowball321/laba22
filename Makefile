.PHONY: all
all: lab-cpp lab-go

lab-cpp: main.cpp cpp1/*.cpp laba1/cpp1/*.cpp h1/*.h laba1/h1/*.h
	$(CXX) -std=c++17 -O2 -Wall -Wextra main.cpp cpp1/*.cpp laba1/cpp1/*.cpp -o $@

lab-go: go/*.go go/go.mod
	cd go && go build -o ../lab-go .
