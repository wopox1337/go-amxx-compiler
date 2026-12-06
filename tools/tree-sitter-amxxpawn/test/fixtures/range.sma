public classify(value) {
    switch (value) {
        case 0..6: return 1;
        case 8, 10..12: return 2;
    }
    return 0;
}
