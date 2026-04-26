#include <map>
#include <string>

//g++ -std=c++20 -fPIC -shared ordered_map.cpp -o liborderedmap.so

// Estrutura interna
struct OrderedMap {
    std::map<std::string, int> data;
};

extern "C" {

    // cria
    OrderedMap* ordered_map_create() {
        return new OrderedMap();
    }

    // destrói
    void ordered_map_destroy(OrderedMap* m) {
        delete m;
    }

    // insere/atualiza
    void ordered_map_set(OrderedMap* m, const char* key, int value) {
        m->data[key] = value;
    }

    // busca
    int ordered_map_get(OrderedMap* m, const char* key, int* out) {
        auto it = m->data.find(key);
        if (it == m->data.end()) return 0;
        *out = it->second;
        return 1;
    }

    // remove
    void ordered_map_delete(OrderedMap* m, const char* key) {
        m->data.erase(key);
    }

    // tamanho
    int ordered_map_size(OrderedMap* m) {
        return static_cast<int>(m->data.size());
    }

}