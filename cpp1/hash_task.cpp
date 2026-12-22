#include "../h1/hash_task.h"
#include "../h1/Set.h"
#include "../h1/input.h"
#include <algorithm>
#include <forward_list>
#include <chrono>
#include <iomanip>
#include <optional>
#include <utility>
#include <vector>

using namespace std;

struct Entry {
  string key, value;
};

class Chains {
  vector<forward_list<Entry>> buckets{10};

  void insert(Entry item) {
    auto &list = buckets[hashKey(item.key) % capacity()];
    if (!list.empty()) ++collisions;
    list.push_front(move(item));
  }

public:
  size_t count = 0, collisions = 0;
  size_t capacity() const { return buckets.size(); }

  optional<string> get(const string &key) const {
    for (const auto &item : buckets[hashKey(key) % capacity()])
      if (item.key == key) return item.value;
    return nullopt;
  }

  bool put(const string &key, const string &value) {
    for (auto &item : buckets[hashKey(key) % capacity()])
      if (item.key == key) {
        item.value = value;
        return false;
      }
    insert({key, value});
    if (++count * 10 >= 9 * capacity()) {
      vector<forward_list<Entry>> old(2 * capacity());
      buckets.swap(old);
      for (auto &list : old)
        for (auto &item : list) insert(move(item));
    }
    return true;
  }

  bool remove(const string &key) {
    auto &list = buckets[hashKey(key) % capacity()];
    auto prev = list.before_begin();
    for (auto it = list.begin(); it != list.end(); ++it) {
      if (it->key == key) {
        list.erase_after(prev);
        --count;
        return true;
      }
      prev = it;
    }
    return false;
  }
};

class Cuckoo {
  // Две равные половины массива, ровно одна позиция в каждой.
  vector<optional<Entry>> cells{10};
  uint64_t seed = 0;

  size_t index(const string &key, size_t side) const {
    size_t half = capacity() / 2;
    return side * half + hashKey(key, seed + side) % half;
  }

  size_t findKey(const string &key) const {
    for (size_t side = 0; side < 2; ++side) {
      auto i = index(key, side);
      if (cells[i] && cells[i]->key == key) return i;
    }
    return capacity();
  }

  // При превышении лимита item содержит последнюю вытесненную пару.
  bool place(Entry &item) {
    for (size_t step = 0; step < 128; ++step) {
      auto &cell = cells[index(item.key, step % 2)];
      if (!cell) {
        cell = move(item);
        return true;
      }
      swap(item, *cell);
      ++evictions;
    }
    return false;
  }

  void rebuild(size_t size, optional<Entry> pending) {
    vector<Entry> items;
    if (pending) items.push_back(move(*pending));
    for (auto &cell : cells)
      if (cell) items.push_back(move(*cell));
    for (size_t attempt = 0; ; ++attempt) {
      if (attempt && attempt % 4 == 0) size *= 2;
      seed += 2;
      cells.assign(size, nullopt);
      bool ok = true;
      for (auto item : items)
        if (!place(item)) {
          ok = false;
          break;
        }
      if (ok) return;
    }
  }

public:
  size_t count = 0, evictions = 0;
  size_t capacity() const { return cells.size(); }
  optional<string> get(const string &key) const {
    auto i = findKey(key);
    if (i == capacity()) return nullopt;
    return cells[i]->value;
  }
  bool put(const string &key, const string &value) {
    auto i = findKey(key);
    if (i != capacity()) {
      cells[i]->value = value;
      return false;
    }
    Entry item{key, value};
    ++count;
    if (count * 10 >= 9 * capacity()) rebuild(2 * capacity(), item);
    else if (!place(item)) rebuild(capacity(), item);
    return true;
  }
  bool remove(const string &key) {
    auto i = findKey(key);
    if (i == capacity()) return false;
    cells[i].reset();
    --count;
    return true;
  }
};

void hashes(int n) {
  Chains s;
  Cuckoo c;
  for (int i = 0; i < n; ++i) {
    auto op = read<string>();
    auto key = read<string>();
    if (op == "SET") {
      auto value = read<string>();
      check(s.put(key, value) == c.put(key, value));
    } else if (op == "GET") {
      auto value = s.get(key);
      check(value == c.get(key));
      cout << value.value_or("NOT_FOUND") << '\n';
    } else if (op == "DEL") {
      bool removed = s.remove(key);
      check(removed == c.remove(key));
      cout << (removed ? "OK" : "NOT_FOUND") << '\n';
    } else check(false);
  }
  cout << "chains " << s.count << " " << s.capacity() << " " << s.collisions
       << "\ncuckoo " << c.count << " " << c.capacity() << " " << c.evictions
       << '\n';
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
      added += table.put(k, "value");
    auto middle = Clock::now();
    for (const auto &k : keys)
      found += table.get(k) == "value";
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
    printResult(measure(keys, &Chains::collisions));
    printResult(measure(keys, &Cuckoo::evictions));
    cout << '\n';
  }
}
