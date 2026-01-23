#include <algorithm>
#include <fstream>
#include <functional>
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
  std::ifstream file("input.txt");

  if (!file) {
    std::cout << "Failed to open file!";
    return 1;
  }

  std::string line;
  std::vector<int> numbers;
  std::vector<int> carriedCalories;

  while (std::getline(file, line)) {
    if (line.empty()) {
      int numSize = combineNumbers(numbers);
      carriedCalories.push_back(numSize);
      numbers.clear();
      continue;
    }
    numbers.push_back(std::stoi(line));
  }

  int numSize = combineNumbers(numbers);
  carriedCalories.push_back(numSize);

  std::sort(carriedCalories.begin(), carriedCalories.end(), std::greater<>());

  std::cout << "1. Place: " << carriedCalories[0] << "\n";
  std::cout << "2. Place: " << carriedCalories[1] << "\n";
  std::cout << "3. Place: " << carriedCalories[2] << "\n";

  int c = carriedCalories[0] + carriedCalories[1] + carriedCalories[2];
  std::cout << "combined: " << c << "\n";

  // std::cout << "Biggest number: " << biggestNumber << "\n";
  return 0;
}
