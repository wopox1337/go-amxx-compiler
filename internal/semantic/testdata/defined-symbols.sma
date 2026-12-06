#pragma semicolon 1
new ReadyFlag;
const SourceLimit = 7;

#if defined(ReadyFlag) && defined SourceLimit && SourceLimit == 7 && defined(CLI_SETTING) && CLI_SETTING == 2 && !defined(ABSENT_API)
    public main() { return ReadyFlag; }
#else
    public main() { return -1; }
#endif
