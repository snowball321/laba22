#include "../h1/stack.h"
#include "../h1/input.h"
#include "../laba1/h1/Stack.h"
#include <vector>

using namespace std;

void brackets() {
  string s;
  getline(cin, s);
  Stack st{};
  vector<bool> skip(s.size());
  for (size_t i = 0; i < s.size(); i++) {
    if (s[i] == '(')
      st.push(to_string(i));
    if (s[i] == ')') {
      if (st.size)
        st.pop();
      else
        skip[i] = true;
    }
  }
  while (st.size)
    skip[stoull(st.pop())] = true;
  for (size_t i = 0; i < s.size(); i++)
    if (!skip[i])
      cout << s[i];
  cout << '\n';
}
