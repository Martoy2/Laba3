#include <gtest/gtest.h>
#include "../structures/serialization.h"

TEST(Serialization, EmptyString) {
    EXPECT_EQ(escapeValue(""), "\\e");
    EXPECT_EQ(unescapeValue("\\e"), "");
}

TEST(Serialization, SpecialCharacters) {
    EXPECT_EQ(escapeValue("a b"), "a\\sb");
    EXPECT_EQ(escapeValue("\t\n\r\\"), "\\t\\n\\r\\\\");
}

TEST(Serialization, RoundTrip) {
    std::string value = "hello world\twith\nall\rkinds\\of chars";
    EXPECT_EQ(unescapeValue(escapeValue(value)), value);
}

TEST(Serialization, BackslashAtEnd) {
    EXPECT_EQ(unescapeValue("abc\\"), "abc\\");
}
