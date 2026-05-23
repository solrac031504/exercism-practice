// interest_rate returns the interest rate for the provided balance.
double interest_rate(double balance) {
    if (balance < 0) {
        return 3.213;
    }
    else if (balance >= 0 && balance < 1000) {
        return 0.5;
    }
    else if (balance >= 1000 && balance < 5000) {
        return 1.621;
    }
    else {
        return 2.475;
    }
}

// annual_balance_update calculates the annual balance update, taking into
// account the interest rate.
double annual_balance_update(double balance) {
    return balance * (1 + interest_rate(balance) / 100);
}

// yearly_interest calculates the yearly interest for the provided balance.
double yearly_interest(double balance) {
    return annual_balance_update(balance) - balance;
}

// years_until_desired_balance calculates the minimum number of years required
// to reach the desired balance.
int years_until_desired_balance(double balance, double target_balance) {
    double curr_balance {balance};
    int years {0};

    while (curr_balance < target_balance) {
        years++;

        curr_balance = annual_balance_update(curr_balance);
    }

    return years;
}
