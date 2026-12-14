#include "binary.h"
#include <cstdint>
#include <sstream>
#include <stdexcept>
#include <string>
#include "serialization.h"

void writeNumber(std::ostream& out, std::uint32_t number) {  // O(1)
    for (int i = 0; i < 4; ++i) {
        out.put(static_cast<char>((number >> (8 * i)) & 0xFF));
    }
}

std::uint32_t readNumber(std::istream& in) {  // O(1)
    std::uint32_t number = 0;
    for (int i = 0; i < 4; ++i) {
        int byte = in.get();
        if (byte == EOF) {
            throw std::runtime_error("Binary: unexpected end of file");
        }
        number |= static_cast<std::uint32_t>(static_cast<unsigned char>(byte)) << (8 * i);
    }
    return number;
}

void saveBinary(std::ostream& out, const Container& container) {  // O(n)
    std::istringstream tokens(container.serialize());
    std::string token;
    std::string values;
    std::uint32_t count = 0;
    while (tokens >> token) {
        std::string value = unescapeValue(token);
        std::ostringstream item;
        writeNumber(item, static_cast<std::uint32_t>(value.size()));
        item << value;
        values += item.str();
        ++count;
    }

    out.put(container.type());
    writeNumber(out, count);
    out << values;
}

void loadBinary(std::istream& in, Container& container) {  // O(n)
    int type = in.get();
    if (type == EOF || static_cast<char>(type) != container.type()) {
        throw std::runtime_error("Binary: wrong container type");
    }

    std::uint32_t count = readNumber(in);
    std::string line;
    for (std::uint32_t i = 0; i < count; ++i) {
        std::uint32_t length = readNumber(in);
        std::string value(length, '\0');
        in.read(value.data(), length);
        if (static_cast<std::uint32_t>(in.gcount()) != length) {
            throw std::runtime_error("Binary: unexpected end of file");
        }

        if (!line.empty()) {
            line += ' ';
        }
        line += escapeValue(value);
    }

    container.deserialize(line);
}
