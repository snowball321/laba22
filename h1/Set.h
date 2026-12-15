#pragma once
#include "../laba1/h1/SinglyList.h"
#include <cstdint>
#include <utility>
#include <vector>

// Одинаковая функция в обеих версиях, арифметика по модулю 2^64.
inline uint64_t hashKey(const std::string &s, uint64_t seed = 0) {
  uint64_t h = 14695981039346656037ULL ^ seed;
  for (unsigned char c : s)
    h = (h ^ c) * 1099511628211ULL;
  h ^= h >> 33;
  h *= 0xff51afd7ed558ccdULL;
  return h ^ (h >> 33);
}
class Set {
  std::vector<SinglyNode *> buckets;
  void insert(const std::string &s) {
    auto &head = buckets[hashKey(s) % buckets.size()];
    if (head)
      collisions++;
    head = new SinglyNode{s, head};
    count++;
  }

public:
  size_t count = 0, collisions = 0;
  Set() : buckets(10) {}
  Set(const Set &) = delete;
  ~Set() {
    for (auto head : buckets)
      while (head) {
        auto p = head;
        head = head->next;
        delete p;
      }
  }
  size_t capacity() const { return buckets.size(); }
  bool contains(const std::string &s) const {
    for (auto p = buckets[hashKey(s) % capacity()]; p; p = p->next)
      if (p->val == s)
        return true;
    return false;
  }
  bool add(const std::string &s) {
    if (contains(s))
      return false;
    insert(s);
    if (count * 10 >= capacity() * 9) {
      auto old = std::move(buckets);
      buckets.assign(old.size() * 2, nullptr);
      count = 0;
      for (auto head : old)
        while (head) {
          insert(head->val);
          auto p = head;
          head = head->next;
          delete p;
        }
    }
    return true;
  }
  bool remove(const std::string &s) {
    auto link = &buckets[hashKey(s) % capacity()];
    while (*link) {
      auto p = *link;
      if (p->val == s) {
        *link = p->next;
        delete p;
        count--;
        return true;
      }
      link = &p->next;
    }
    return false;
  }
  template <class F> void each(F f) const {
    for (auto head : buckets)
      for (auto p = head; p; p = p->next)
        f(p->val);
  }
};

void fileSet(std::string path, std::string query);
