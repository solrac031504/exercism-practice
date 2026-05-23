#include "darts.h"

namespace darts {

    float radius(float x, float y) {
        return sqrt(pow(x, 2) + pow(y, 2));
    }

    int score(float x, float y) {
        float rad = radius(x, y);

        if (rad <= inner_radius) {
            return 10;
        }
        else if (rad <= middle_radius) {
            return 5;
        }
        else if (rad <= target_radius) {
            return 1;
        }
        else {
            return 0;
        }
    }

}  // namespace darts
