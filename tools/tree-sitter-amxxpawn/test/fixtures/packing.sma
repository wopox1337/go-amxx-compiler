public stock const PlayerLimit;

new g_Buffer[17 char];

public plugin_init()
{
    new String[17 char];
    String[0] = (17 char) * 2;
    g_Buffer[0] = String[0];
    return g_Buffer[0] + PlayerLimit;
}
