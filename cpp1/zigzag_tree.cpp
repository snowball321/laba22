#include "../h1/zigzag_tree.h"
#include "../h1/input.h"
#include "../laba1/h1/CompleteTree.h"
#include "../laba1/h1/Queue.h"
#include <vector>

using namespace std;

void tree(int n) {
  vector<TreeNode> nodes(n);
  for (int i = 0; i < n; i++) {
    nodes[i].val = read<string>();
    if (i) {
      auto &p = nodes[(i - 1) / 2];
      (i % 2 ? p.left : p.right) = &nodes[i];
    }
  }
  Queue q{};
  if (n)
    q.push("0");
  bool reverseLevel = false;
  while (q.size) {
    int width = q.size;
    vector<string> level(width);
    for (int i = 0; i < width; i++) {
      auto &p = nodes[stoi(q.pop())];
      level[reverseLevel ? width - 1 - i : i] = p.val;
      for (auto child : {p.left, p.right})
        if (child)
          q.push(to_string(child - nodes.data()));
    }
    for (auto &x : level)
      cout << x << " ";
    reverseLevel = !reverseLevel;
  }
  cout << '\n';
}
