#include "../h1/sumarray.h"
#include "../h1/input.h"
#include "../laba1/h1/Array.h"
#include <unordered_map>
#include <vector>

using namespace std;

void subarrays(int n) {
  Num target = read<int>();
  vector<int> input(n);
  for (auto &x : input)
    x = read<int>();
  MyArray a;
  a.init();
  unordered_map<Num, vector<int>> starts;
  starts[0] = {0};
  Num sum = 0;
  bool found = false;
  for (int i = 0; i < n; i++) {
    a.push_back(to_string(input[i]));
    sum += input[i];
    auto it = starts.find(sum - target);
    if (it != starts.end())
      for (int left : it->second) {
        found = true;
        for (int j = left; j <= i; j++)
          cout << a.data[j] << (j == i ? "\n" : " ");
      }
    starts[sum].push_back(i + 1);
  }
  a.destroy();
  if (!found)
    cout << "NONE\n";
}
