#include "../h1/partition.h"
#include "../h1/Set.h"
#include "../h1/input.h"
#include <algorithm>
#include <unordered_map>
#include <vector>

using namespace std;

void partitionSet(int n) {
  Set s;
  vector<int> a;
  Num total = 0;
  for (int i = 0; i < n; i++) {
    int x = read<int>();
    check(x > 0);
    if (s.add(to_string(x))) {
      a.push_back(x);
      total += x;
    }
  }
  // Для каждой суммы запоминаем индекс последнего добавленного числа.
  unordered_map<Num, size_t> last;
  vector<Num> sums{0};
  Num best = 0;
  for (size_t i = 0; i < a.size() && best < total / 2; i++) {
    for (size_t j = sums.size(); j > 0; j--) {
      Num v = sums[j - 1] + a[i];
      if (v <= total / 2 && last.emplace(v, i).second) {
        sums.push_back(v);
        best = max(best, v);
      }
    }
  }
  for (Num v = best; v;) {
    int x = a[last.at(v)];
    s.remove(to_string(x));
    v -= x;
  }
  for (bool remaining : {false, true}) {
    for (int x : a)
      if (s.contains(to_string(x)) == remaining)
        cout << x << " ";
    cout << '\n';
  }
  cout << total - 2 * best << '\n';
}
