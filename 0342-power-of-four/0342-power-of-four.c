bool isPowerOfFour(int n) {
//0x55555555 is the mask reprsenting power of 4 
    return n > 0 && !(n & (n - 1)) && (0x55555555 & n);
}