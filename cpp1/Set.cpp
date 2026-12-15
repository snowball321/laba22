#include "../h1/Set.h"
#include "../h1/input.h"
#include <filesystem>
#include <fstream>
#include <sstream>
#include <vector>

using namespace std;

void fileSet(string path, string query) {
  istringstream in(query);
  string op, k, extra;
  check(bool(in >> op >> k) && !(in >> extra));
  Set s;
  ifstream file(path);
  check(file.is_open() || !filesystem::exists(path));
  string x;
  while (file >> x)
    s.add(x);
  check(!file.bad());
  file.close();
  if (op == "SET_AT") {
    cout << (s.contains(k) ? "YES" : "NO") << '\n';
    return;
  }
  check(op == "SETADD" || op == "SETDEL");
  if (op == "SETADD")
    s.add(k);
  else
    s.remove(k);
  ofstream out(path);
  s.each([&](auto &key) { out << key << '\n'; });
  out.close();
  check(bool(out));
}
