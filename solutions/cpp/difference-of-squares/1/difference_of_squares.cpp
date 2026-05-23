#include "difference_of_squares.h"

namespace difference_of_squares {

    int square_of_sum(int max) {
        int ret_val {0};

        for (int i {1}; i <= max; i++) {
            ret_val += i;
        }

        return pow(ret_val, 2);
    }

    int sum_of_squares(int max) {
        int ret_val {0};

        for (int i {1}; i <= max; i++) {
            ret_val += pow(i, 2);
        }

        return ret_val;
    }

    int difference(int max) {
        return square_of_sum(max) - sum_of_squares(max);
    }

}  // namespace difference_of_squares
