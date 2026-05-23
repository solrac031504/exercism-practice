#include "trinary.h"

namespace trinary {

    int to_decimal(std::string number) {
        int exp {(int)number.length() - 1};
        int ret_val {0};

        for (char c : number) {
            if (!std::isdigit(c)) return 0;
            
            int curr_val {c - '0'};

            ret_val += curr_val * pow(3, exp--);
        }

        return ret_val;
    }

}  // namespace trinary
