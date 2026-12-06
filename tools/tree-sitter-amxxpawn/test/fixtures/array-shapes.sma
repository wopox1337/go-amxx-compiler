#define MEMBER(%0) { %0, (%0 * 2) }
#define ROWMAX(%0) (sizeof %0 - 1)

new const Rows[][] = {
    MEMBER(5),
    MEMBER(7)
};

public plugin_init()
{
    return Rows[1][ROWMAX(Rows[])];
}
