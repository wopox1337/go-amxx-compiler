#pragma semicolon 1
#pragma ctrlchar 92

public quote_with_backslash() {
    new label[] = "mode: \"";
    return label[6];
}

#pragma ctrlchar
public quote_with_caret() {
    new label[] = "mode: ^"";
    return label[6];
}
