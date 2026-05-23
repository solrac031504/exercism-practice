#include "raindrops.h"

namespace raindrops {

    std::string convert(int number) {
        std::string retVal{""};

        if(number % 3 == 0) {
            retVal = retVal + "Pling";
        }

        if(number % 5 == 0) {
            retVal = retVal + "Plang";
        }

        if(number % 7 == 0) {
            retVal = retVal + "Plong";
        }

        if (retVal == "") {
            return std::to_string(number);
        }
        else {
            return retVal;
        }
    }

}  // namespace raindrops
