#include <fstream>
#include <iostream>
#include <string>
#include <vector>

int combineNumbers(const std::vector<int> &numbers) {
  int numSize = 0;
  for (int n : numbers) {
    numSize += n;
  }
  return numSize;
}

int main() {
  std::ifstream file("input_test.txt");

  if (!file) {
    std::cout << "Failed to open file!";
    return 1;
  }

  std::string line;
  std::vector<int> numbers;
  int biggestNumber = 0;

  while (std::getline(file, line)) {
    if (line.empty()) {
      int numSize = combineNumbers(numbers);
      if (numSize > biggestNumber) {
        biggestNumber = numSize;
      }
      numbers.clear();
      continue;
    }
    numbers.push_back(std::stoi(line));
  }

  int numSize = combineNumbers(numbers);
  if (numSize > biggestNumber) {
    biggestNumber = numSize;
  }

  std::cout << "Biggest number: " << biggestNumber << "\n";
  return 0;
}
