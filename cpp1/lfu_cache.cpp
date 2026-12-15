#include "../h1/lfu_cache.h"
#include "../h1/input.h"
#include <vector>

using namespace std;

#include <unordered_map>
// Двусвязный список ЛР1 хранит порядок последних обращений.
// Узлами владеет индекс, ссылки на них сохраняются при перехешировании.
class LFU {
  struct DoublyNode {
    int key, value;
    long long freq = 1;
    DoublyNode *prev = nullptr, *next = nullptr;
  };
  std::size_t capacity;
  std::unordered_map<int, DoublyNode> index;
  DoublyNode *head = nullptr, *tail = nullptr;
  void unlink(DoublyNode *p) {
    if (p->prev)
      p->prev->next = p->next;
    else
      head = p->next;
    if (p->next)
      p->next->prev = p->prev;
    else
      tail = p->prev;
  }
  void pushBack(DoublyNode *p) {
    p->prev = tail;
    p->next = nullptr;
    if (tail)
      tail->next = p;
    else
      head = p;
    tail = p;
  }

public:
  explicit LFU(std::size_t cap) : capacity(cap) {}
  LFU(const LFU &) = delete;
  int get(int k) {
    if (!index.count(k))
      return -1;
    auto p = &index.at(k);
    p->freq++;
    unlink(p);
    pushBack(p);
    return p->value;
  }
  void set(int k, int v) {
    if (!capacity)
      return;
    if (index.count(k)) {
      get(k);
      index.at(k).value = v;
      return;
    }
    if (index.size() == capacity) {
      auto victim = head;
      for (auto p = head->next; p; p = p->next)
        if (p->freq < victim->freq)
          victim = p;
      int key = victim->key;
      unlink(victim);
      index.erase(key);
    }
    auto it = index.emplace(k, DoublyNode{k, v});
    pushBack(&it.first->second);
  }
};

void cache() {
  LFU c(length());
  int q = length();
  while (q--) {
    auto op = read<string>();
    int k = read<int>();
    if (op == "GET")
      cout << c.get(k) << " ";
    else {
      check(op == "SET");
      c.set(k, read<int>());
    }
  }
  cout << '\n';
}
