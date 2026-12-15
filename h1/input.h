#pragma once
#include <iostream>
#include <stdexcept>
#include <string>
using Num = long long;
inline void check(bool ok) {
  if (!ok)
    throw std::runtime_error("Ошибка ввода или файла");
}
template <class T> T read() {
  T x;
  check(bool(std::cin >> x));
  return x;
}
inline int length() {
  int n = read<int>();
  check(n >= 0);
  return n;
}
