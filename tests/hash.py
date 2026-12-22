"""Run from repository root after make."""
import subprocess

def check(ops):
    expected = []
    data = {}
    for op in ops:
        name, key, *args = op.split()
        if name == 'SET':
            data[key] = args[0]
        elif name == 'GET':
            expected.append(data.get(key, 'NOT_FOUND'))
        else:
            expected.append('OK' if data.pop(key, None) is not None else 'NOT_FOUND')
    request = str(len(ops)) + '\n' + '\n'.join(ops)
    stats = []
    for app in ('./lab-cpp', './lab-go'):
        output = subprocess.check_output([app, '6'], input=request, text=True,
                                         timeout=30).splitlines()
        assert output[:-2] == expected, app
        rows = [line.split() for line in output[-2:]]
        assert [row[0] for row in rows] == ['chains', 'cuckoo']
        assert all(int(row[1]) == len(data) for row in rows)
        stats.append(rows)
    assert stats[0] == stats[1]
    return stats[0]

check([])
check(['GET a', 'SET a 1', 'SET a 2', 'GET a', 'DEL a', 'DEL a', 'GET a'])
ops = [f'SET {i} v{i}' for i in range(1, 10)]
assert check(ops[:8])[0][2] == '10'
assert check(ops)[0][2] == '20'
# Three keys with identical initial positions force a cuckoo cycle.
def index(key, seed):
    h = 14695981039346656037 ^ seed
    for byte in key.encode():
        h = ((h ^ byte) * 1099511628211) % (1 << 64)
    h = ((h ^ (h >> 33)) * 0xff51afd7ed558ccd) % (1 << 64)
    return (h ^ (h >> 33)) % 5

keys = [str(i) for i in range(500) if index(str(i), 0) == index(str(i), 1) == 0][:3]
assert len(keys) == 3
stats = check([f'SET {k} v{k}' for k in keys] + [f'GET {k}' for k in keys])
assert int(stats[1][3]) >= 128
check([f'SET k{i} v{i}' for i in range(10000)] +
      [f'GET k{i}' for i in range(10000)] +
      [f'DEL k{i}' for i in range(0, 10000, 2)] +
      [f'GET k{i}' for i in range(10000)])
print('OK: C++ and Go')
