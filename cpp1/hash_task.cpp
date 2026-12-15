#include "../h1/hash_task.h"
#include "../h1/Set.h"
#include "../h1/input.h"
#include <algorithm>
#include <chrono>
#include <iomanip>
#include <optional>
#include <utility>
#include <vector>

using namespace std;

// Два возможных блока по 4 ячейки для каждого ключа.
class Cuckoo {
  using Cell = std::optional<std::string>;
  std::vector<Cell> cells;
  size_t block(const std::string &key, size_t side) const {
    return (2 * (hashKey(key, side) % (capacity() / 8)) + side) * 4;
  }
  void place(std::string key) {
    size_t side = 0;
    for (size_t step = 0; step < 128; step++) {
      size_t start = block(key, side);
      for (size_t j = start; j < start + 4; j++)
        if (!cells[j]) {
          cells[j] = key;
          count++;
          return;
        }
      std::swap(*cells[start + (step / 2) % 4], key);
      evictions++;
      side ^= 1;
    }
    // Последний вытесненный ключ тоже нужно сохранить.
    grow();
    place(key);
  }
  void grow() {
    auto old = std::move(cells);
    cells.assign(old.size() * 2, std::nullopt);
    count = 0;
    for (auto &x : old)
      if (x)
        place(*x);
  }
  Cell *find(const std::string &key) {
    for (size_t side = 0; side < 2; side++) {
      auto start = block(key, side);
      for (size_t j = start; j < start + 4; j++)
        if (cells[j] == key)
          return &cells[j];
    }
    return nullptr;
  }

public:
  size_t count = 0, evictions = 0;
  Cuckoo() : cells(40) {}
  size_t capacity() const { return cells.size(); }
  bool contains(const std::string &key) { return find(key) != nullptr; }
  bool add(const std::string &key) {
    if (contains(key))
      return false;
    place(key);
    if (count * 10 >= capacity() * 9)
      grow();
    return true;
  }
  bool remove(const std::string &key) {
    auto p = find(key);
    if (!p)
      return false;
    p->reset();
    count--;
    return true;
  }
};

void hashes(int n) {
  Set s;
  Cuckoo c;
  vector<string> keys(n);
  for (auto &k : keys) {
    k = read<string>();
    check(s.add(k) == c.add(k));
  }
  for (auto &k : keys)
    check(s.contains(k) && c.contains(k));
  cout << "chains " << s.count << " " << s.capacity() << " " << s.collisions
       << "\ncuckoo " << c.count << " " << c.capacity() << " " << c.evictions
       << '\n';
  for (auto &k : keys)
    check(s.remove(k) == c.remove(k));
  check(!s.count && !c.count);
}

namespace {
struct Result {
  double insertUs, searchUs;
  size_t capacity, events;
};

// Время всей серии операций. Создание таблицы и ключей в замер не входит.
template <class Table>
Result measure(const vector<string> &keys, size_t Table::*counter) {
  using Clock = chrono::steady_clock;
  using Micros = chrono::duration<double, micro>;
  vector<double> insertion, search;
  size_t capacity = 0, events = 0;
  for (int run = 0; run < 11; ++run) {
    Table table;
    size_t added = 0, found = 0;
    auto start = Clock::now();
    for (const auto &k : keys)
      added += table.add(k);
    auto middle = Clock::now();
    for (const auto &k : keys)
      found += table.contains(k);
    auto end = Clock::now();
    check(added == keys.size() && found == keys.size());
    insertion.push_back(Micros(middle - start).count());
    search.push_back(Micros(end - middle).count());
    capacity = table.capacity();
    events = table.*counter;
  }
  sort(insertion.begin(), insertion.end());
  sort(search.begin(), search.end());
  return {insertion[insertion.size() / 2], search[search.size() / 2], capacity,
          events};
}

void printResult(const Result &r) {
  cout << " | " << setw(5) << r.capacity << " " << setw(8) << r.insertUs << " "
       << setw(8) << r.searchUs << " " << setw(10) << r.events;
}
} // namespace

void benchmarkHashes() {
  cout << "Время в мкс, медиана 11 запусков\n"
       << "      |          Метод цепочек             |       Хеширование "
          "кукушки\n"
       << "    N |   Cap  Вставка    Поиск   Коллизии |   Cap  Вставка    "
          "Поиск Вытеснения\n"
       << fixed << setprecision(1);
  for (int n : {100, 200, 300, 450, 1000, 10000}) {
    vector<string> keys;
    for (int i = 1; i <= n; ++i)
      keys.push_back(to_string(i));
    cout << setw(5) << n;
    printResult(measure(keys, &Set::collisions));
    printResult(measure(keys, &Cuckoo::evictions));
    cout << '\n';
  }
}
