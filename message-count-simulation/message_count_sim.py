"""Message-count simulation for the two-level consensus protocol (Section 3.3, Supplementary Section S3).

Counts messages by enumerating every transmission of one consensus instance
(normal case) and checks the totals against Equations (1) and (2).
Usage: python3 message_count_sim.py [k] [n_min] [n_max]  -> writes message_counts.csv
"""
import csv, math, sys

def form_groups(n, k):
    """Algorithm S1: sequential assignment; a last group smaller than 4 is merged."""
    g = math.ceil(n / k)
    sizes = [k] * (g - 1) + [n - (g - 1) * k]
    if g > 1 and sizes[-1] < 4:
        rest = sizes.pop()
        for i in range(rest):
            sizes[i % len(sizes)] += 1
    return sizes

def pbft_instance(m):
    """Enumerate one PBFT instance among m replicas: pre-prepare, prepare, commit."""
    msgs = 0
    msgs += m - 1                                   # pre-prepare: primary -> others
    msgs += sum(1 for i in range(m) for j in range(m) if i != j)  # prepare: all-to-all
    msgs += sum(1 for i in range(m) for j in range(m) if i != j)  # commit: all-to-all
    return msgs

def cross_group(n, k):
    sizes = form_groups(n, k)
    g = len(sizes)
    if g == 1:
        return pbft_instance(n), sizes
    internal = sum(2 * pbft_instance(s) for s in sizes)   # two internal agreements per group
    global_level = pbft_instance(g)                       # PBFT among the g groups
    delivery = sum(s - 1 for s in sizes)                  # leaders -> members
    return internal + global_level + delivery, sizes

def eq1(m): return (m - 1) + 2 * m * (m - 1)

def eq2(n, sizes):
    g = len(sizes)
    return eq1(n) if g == 1 else 2 * sum(eq1(s) for s in sizes) + eq1(g) + (n - g)

if __name__ == "__main__":
    k = int(sys.argv[1]) if len(sys.argv) > 1 else 5
    lo = int(sys.argv[2]) if len(sys.argv) > 2 else 4
    hi = int(sys.argv[3]) if len(sys.argv) > 3 else 100
    with open("message_counts.csv", "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["n", "k", "g", "group_sizes", "pbft", "local", "cross_group", "reduction_pct"])
        for n in range(lo, hi + 1):
            kk = min(k, n)
            cross, sizes = cross_group(n, kk)
            assert cross == eq2(n, sizes), n
            assert pbft_instance(n) == eq1(n)
            p = pbft_instance(n)
            w.writerow([n, kk, len(sizes), "-".join(map(str, sizes)), p,
                        pbft_instance(sizes[0]), cross, round(100 * (1 - cross / p), 1)])
    print("wrote message_counts.csv; enumeration matches Equations (1) and (2) for all n")
