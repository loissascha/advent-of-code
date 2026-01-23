#include <fstream>
#include <iostream>
#include <string>

int main() {
  std::ifstream file("input_test.txt");

  if (!file) {
    std::cout << "Failed to open file!";
    return 1;
  }

  std::string line;
  while (std::getline(file, line)) {
    if (line == "") {
      std::cout << "empty line\n";
    }
    std::cout << line << "\n";
  }
  return 0;
}
