#include "leap.h"

namespace leap {

    bool is_leap_year(int year) {
        if (year % 4 == 0) {
            return (year % 100 == 0) ? (year % 400 == 0) : true;
        }
        else {
            return false;
        }
    }

}  // namespace leap
