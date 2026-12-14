#include <benchmark/benchmark.h>
#include <sstream>
#include <string>
#include <vector>
#include "../structures/array.h"
#include "../structures/forward_list.h"
#include "../structures/doubly_list.h"
#include "../structures/stack.h"
#include "../structures/queue.h"
#include "../structures/avl_tree.h"
#include "../structures/hash_table.h"
#include "../structures/hash_set.h"
#include "../structures/binary.h"

// n строк "0", "1", ... — общие входные данные для всех замеров
static std::vector<std::string> keys(std::size_t n) {
    std::vector<std::string> result;
    for (std::size_t i = 0; i < n; ++i) {
        result.push_back(std::to_string(i));
    }
    return result;
}

// ---------- Массив ----------

static void BM_ArrayPushBack(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        Array a;
        for (const auto& v : values) a.pushBack(v);
        benchmark::DoNotOptimize(a);
    }
}
BENCHMARK(BM_ArrayPushBack)->Arg(1000)->Arg(10000);

static void BM_ArrayGet(benchmark::State& state) {
    Array a;
    for (const auto& v : keys(state.range(0))) a.pushBack(v);
    std::size_t i = 0;
    for (auto _ : state) {
        benchmark::DoNotOptimize(a.get(i));
        i = (i + 1) % a.size();
    }
}
BENCHMARK(BM_ArrayGet)->Arg(1000)->Arg(10000);

static void BM_ArrayInsertFront(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        Array a;
        for (const auto& v : values) a.insert(0, v);
        benchmark::DoNotOptimize(a);
    }
}
BENCHMARK(BM_ArrayInsertFront)->Arg(1000)->Arg(10000);

// ---------- Списки ----------

static void BM_ForwardListPushBack(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        ForwardList list;
        for (const auto& v : values) list.pushBack(v);
        benchmark::DoNotOptimize(list);
    }
}
BENCHMARK(BM_ForwardListPushBack)->Arg(1000)->Arg(10000);

static void BM_ForwardListFind(benchmark::State& state) {
    ForwardList list;
    for (const auto& v : keys(state.range(0))) list.pushBack(v);
    std::string last = std::to_string(state.range(0) - 1);
    for (auto _ : state) {
        benchmark::DoNotOptimize(list.find(last));
    }
}
BENCHMARK(BM_ForwardListFind)->Arg(1000)->Arg(10000);

static void BM_DoublyListPushBack(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        DoublyList list;
        for (const auto& v : values) list.pushBack(v);
        benchmark::DoNotOptimize(list);
    }
}
BENCHMARK(BM_DoublyListPushBack)->Arg(1000)->Arg(10000);

static void BM_DoublyListPopBack(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        DoublyList list;
        for (const auto& v : values) list.pushBack(v);
        while (!list.empty()) list.popBack();
    }
}
BENCHMARK(BM_DoublyListPopBack)->Arg(1000)->Arg(10000);

// ---------- Стек и очередь ----------

static void BM_StackPushPop(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        Stack s;
        for (const auto& v : values) s.push(v);
        while (!s.empty()) benchmark::DoNotOptimize(s.pop());
    }
}
BENCHMARK(BM_StackPushPop)->Arg(1000)->Arg(10000);

static void BM_QueuePushPop(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        Queue q;
        for (const auto& v : values) q.push(v);
        while (!q.empty()) benchmark::DoNotOptimize(q.pop());
    }
}
BENCHMARK(BM_QueuePushPop)->Arg(1000)->Arg(10000);

// ---------- АВЛ-дерево ----------

static void BM_AVLTreeInsert(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        AVLTree tree;
        for (const auto& v : values) tree.insert(v);
        benchmark::DoNotOptimize(tree);
    }
}
BENCHMARK(BM_AVLTreeInsert)->Arg(1000)->Arg(10000);

static void BM_AVLTreeFind(benchmark::State& state) {
    AVLTree tree;
    auto values = keys(state.range(0));
    for (const auto& v : values) tree.insert(v);
    std::size_t i = 0;
    for (auto _ : state) {
        benchmark::DoNotOptimize(tree.find(values[i]));
        i = (i + 1) % values.size();
    }
}
BENCHMARK(BM_AVLTreeFind)->Arg(1000)->Arg(10000);

// ---------- Хеш-таблицы ----------

static void BM_HashTableInsertLinear(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        HashTable<int> table(Probing::Linear);
        for (const auto& v : values) table.insert(v, 1);
        benchmark::DoNotOptimize(table.size());
    }
}
BENCHMARK(BM_HashTableInsertLinear)->Arg(1000)->Arg(10000);

static void BM_HashTableInsertDouble(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        HashTable<int> table(Probing::Double);
        for (const auto& v : values) table.insert(v, 1);
        benchmark::DoNotOptimize(table.size());
    }
}
BENCHMARK(BM_HashTableInsertDouble)->Arg(1000)->Arg(10000);

static void BM_HashTableFind(benchmark::State& state) {
    HashTable<int> table;
    auto values = keys(state.range(0));
    for (const auto& v : values) table.insert(v, 1);
    std::size_t i = 0;
    for (auto _ : state) {
        benchmark::DoNotOptimize(table.find(values[i]));
        i = (i + 1) % values.size();
    }
}
BENCHMARK(BM_HashTableFind)->Arg(1000)->Arg(10000);

static void BM_HashSetAdd(benchmark::State& state) {
    auto values = keys(state.range(0));
    for (auto _ : state) {
        HashSet set;
        for (const auto& v : values) set.add(v);
        benchmark::DoNotOptimize(set);
    }
}
BENCHMARK(BM_HashSetAdd)->Arg(1000)->Arg(10000);

// ---------- Сериализация ----------

static void BM_SerializeText(benchmark::State& state) {
    Array a;
    for (const auto& v : keys(state.range(0))) a.pushBack(v);
    for (auto _ : state) {
        Array loaded;
        loaded.deserialize(a.serialize());
        benchmark::DoNotOptimize(loaded);
    }
}
BENCHMARK(BM_SerializeText)->Arg(1000)->Arg(10000);

static void BM_SerializeBinary(benchmark::State& state) {
    Array a;
    for (const auto& v : keys(state.range(0))) a.pushBack(v);
    for (auto _ : state) {
        std::stringstream buffer;
        saveBinary(buffer, a);
        Array loaded;
        loadBinary(buffer, loaded);
        benchmark::DoNotOptimize(loaded);
    }
}
BENCHMARK(BM_SerializeBinary)->Arg(1000)->Arg(10000);
