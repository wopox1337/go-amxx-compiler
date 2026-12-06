#pragma semicolon 0
#define SUM(%1,%2) ((%1) + \
                   (%2))

public @read_config()
{
    new message[] = "server: ^"ready^" // part of the text"
    new path[] = ^"configs:^backup"
    new word[] = !"ok"
    new data[2]
    data[0] = SUM(1, 2)
    return data[0] + message[0] + path[0] + word{0}
}
