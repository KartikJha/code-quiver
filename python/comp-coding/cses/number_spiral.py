def get_edge_val(e_i):
    return e_i * e_i + e_i + 1


def get_number_spiral_val_at_idx(i, j):
    e_i = i if i > j else j
    e_v = get_edge_val(e_i)
    idx_d = [e_i - i, e_i - j]
    s = e_i % 2

    if idx_d[0] > 0:
        return e_v - idx_d[0] if s > 0 else e_v + idx_d[0]

    if idx_d[1] > 0:
        return e_v + idx_d[1] if s > 0 else e_v - idx_d[1]

    return e_v


if __name__ == "__main__":
    t = int(input())
    for _ in range(t):
        y, x = map(int, input().split())
        print(get_number_spiral_val_at_idx(y - 1, x - 1))
