#include <algorithm>
#include <fstream>
#include <functional>
#include <iostream>
#include <string>
#include <vector>

using std::cout;
using std::ifstream;
using std::string;
using std::vector;

int combineNumbers(const vector<int> &numbers) {
  int numSize = 0;
  for (int n : numbers) {
    numSize += n;
  }
  return numSize;
}

int main() {
  ifstream file("input.txt");

  if (!file) {
    cout << "Failed to open file!";
    return 1;
  }

  string line;
  vector<int> numbers;
  vector<int> carriedCalories;

  while (getline(file, line)) {
    if (line.empty()) {
      int numSize = combineNumbers(numbers);
      carriedCalories.push_back(numSize);
      numbers.clear();
      continue;
    }
    numbers.push_back(stoi(line));
  }

  int numSize = combineNumbers(numbers);
  carriedCalories.push_back(numSize);

  sort(carriedCalories.begin(), carriedCalories.end(), std::greater<>());

  cout << "1. Place: " << carriedCalories[0] << "\n";
  cout << "2. Place: " << carriedCalories[1] << "\n";
  cout << "3. Place: " << carriedCalories[2] << "\n";

  int c = carriedCalories[0] + carriedCalories[1] + carriedCalories[2];
  cout << "combined: " << c << "\n";
  return 0;
}
