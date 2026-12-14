#ifndef INC_2C_LABA3_BINARY_H
#define INC_2C_LABA3_BINARY_H
#include <cstdint>
#include <istream>
#include <ostream>
#include "container.h"

void writeNumber(std::ostream& out, std::uint32_t number);
std::uint32_t readNumber(std::istream& in);

void saveBinary(std::ostream& out, const Container& container);
void loadBinary(std::istream& in, Container& container);

#endif
