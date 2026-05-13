#include <string>

namespace log_line {
std::string message(std::string line) {
    int colonIndex = line.find(":") + 2;

    return line.substr(colonIndex);
}

std::string log_level(std::string line) {
    // return the log level
    int openIndex = line.find("[");
    int closeIndex = line.find("]");

    std::string sub = line.substr(openIndex + 1, closeIndex - 1);

    int strLen = sub.length();
    for (int i = 0; i < strLen; i++) {
        sub[i] = toupper(sub[i]);
    }

    return sub;
}

std::string reformat(std::string line) {
    std::string messagePiece = message(line);
    std::string logLevel = log_level(line);

    return messagePiece + " (" + logLevel + ")";
}
}  // namespace log_line
