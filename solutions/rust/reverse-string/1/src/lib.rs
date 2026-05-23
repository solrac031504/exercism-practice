pub fn reverse(input: &str) -> String {
    let mut ret_val = String::from("");
    
    for c in input.chars() {
        ret_val = c.to_string() + &ret_val;
    }

    return ret_val;
}
