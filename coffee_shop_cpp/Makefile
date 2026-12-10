CXX = g++
CXXFLAGS = -std=c++17 -Wall -Wextra
LIBS = -lpqxx -lpq
TARGET = coffee_shop
SRCS = main.cpp db.cpp queries.cpp

all: $(TARGET)

$(TARGET): $(SRCS)
	$(CXX) $(CXXFLAGS) $(SRCS) $(LIBS) -o $(TARGET)

run: $(TARGET)
	./$(TARGET)

clean:
	rm -f $(TARGET)

.PHONY: all run clean