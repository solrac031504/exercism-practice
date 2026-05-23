#pragma once
#include <cmath>

namespace darts {

    const int inner_radius{1};
    const int middle_radius{5};
    const int target_radius{10};
    
    int score(float x, float y);

    float radius(float x, float y);

}  // namespace darts
