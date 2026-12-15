#include "../h1/hash_task.h"
#include "../h1/Set.h"
#include "../h1/input.h"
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
