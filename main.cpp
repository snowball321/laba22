#include "h1/Set.h"
#include "h1/hash_task.h"
#include "h1/input.h"
#include "h1/lfu_cache.h"
#include "h1/partition.h"
#include "h1/stack.h"
#include "h1/sumarray.h"
#include "h1/zigzag_tree.h"
using namespace std;
int main(int argc, char **argv) try {
  if (argc == 5 && string(argv[1]) == "--file" &&
      string(argv[3]) == "--query") {
    fileSet(argv[2], argv[4]);
    return 0;
  }
  check(argc == 2);
  string task = argv[1];
  if (task == "1")
    brackets();
  else if (task == "3")
    partitionSet(length());
  else if (task == "4")
    subarrays(length());
  else if (task == "5")
    tree(length());
  else if (task == "6")
    hashes(length());
  else if (task == "6.1")
    benchmarkHashes();
  else if (task == "7")
    cache();
  else
    check(false);
} catch (const exception &e) {
  cerr << e.what() << '\n';
  return 1;
}
