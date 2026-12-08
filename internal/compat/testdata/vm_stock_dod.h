// Test-only original VM baseline for the pinned DoD stats plugin.
#pragma once

namespace stock_dod {

// Existing AMX uses one active interpreter at a time in this test runner.
static int step, limit, paused, population;
static cell first_output;
static constexpr cell fake_player = 7;
static const char *empty_names[] = {
    "get_cvar_num", "get_players", "is_user_connected",
    "is_user_connected", "is_user_connected", "get_players"
};

static const char *player_names[] = {
    "get_cvar_num", "get_players", "get_user_rstats", "get_user_rstats", "get_user_rstats",
    "is_user_connected", "get_user_name", "is_user_connected", "get_user_name",
    "is_user_connected", "get_user_name", "get_players", "format", "format", "format",
    "set_hudmessage", "show_hudmessage"
};

static cell AMX_NATIVE_CALL unexpected(AMX *vm, cell *) {
    fprintf(stderr, "Unexpected native at trace step %d\n", step);
    amx_RaiseError(vm, AMX_ERR_NATIVE);
    return 0;
}
static bool match(AMX *vm, cell address, const char *expected) {
    cell *ptr = nullptr;
    char actual[80];
    return amx_GetAddr(vm, address, &ptr) == AMX_ERR_NONE &&
        amx_GetString(actual, ptr, 0, sizeof(actual)) == AMX_ERR_NONE &&
        strcmp(expected, actual) == 0;
}
static bool take(const char *name) {
    if (step >= limit || strcmp(name, (population ? player_names : empty_names)[step]) != 0) return false;
    ++step;
    return true;
}
static cell AMX_NATIVE_CALL cvar(AMX *vm, cell *p) {
    if (!take("get_cvar_num") || p[0] != sizeof(cell) ||
        !match(vm, p[1], "dodstats_pause")) return unexpected(vm, p);
    return paused;
}
static cell AMX_NATIVE_CALL players(AMX *vm, cell *p) {
    cell *count = nullptr;
    if (!take("get_players") || p[0] != 4 * sizeof(cell) ||
        !match(vm, p[3], step == 2 ? "" : "c") || !match(vm, p[4], "") ||
        amx_GetAddr(vm, p[2], &count) != AMX_ERR_NONE) return unexpected(vm, p);
    *count = population;
    if (population) {
        cell *array = nullptr;
        if (amx_GetAddr(vm, p[1], &array)) return unexpected(vm, p);
        *array = fake_player;
    }
    return 0;
}
static cell AMX_NATIVE_CALL connected(AMX *vm, cell *p) {
    if (!take("is_user_connected") || p[0] != sizeof(cell) || p[1] != (population ? fake_player : 0))
        return unexpected(vm, p);
    return population;
}
static cell AMX_NATIVE_CALL rstats(AMX *vm, cell *p) {
    cell *stats = nullptr, *body = nullptr;
    if (!take("get_user_rstats") || p[0] != 3 * sizeof(cell) || p[1] != fake_player ||
        amx_GetAddr(vm, p[2], &stats) || amx_GetAddr(vm, p[3], &body)) return unexpected(vm, p);
    const cell values[] = {2, 0, 1, 0, 9, 3, 42, 17, 0};
    std::memcpy(stats, values, sizeof(values));
    std::memset(body, 0, 8 * sizeof(cell));
    return 1;
}
static cell AMX_NATIVE_CALL player_name(AMX *vm, cell *p) {
    cell *out = nullptr;
    if (!take("get_user_name") || p[0] != 3 * sizeof(cell) || p[1] != fake_player ||
        p[3] != 31 || amx_GetAddr(vm, p[2], &out)) return unexpected(vm, p);
    amx_SetString(out, "Tester", 0, 0, 32);
    return 6;
}
static bool integer(AMX *vm, cell address, cell expected) {
    cell *ptr = nullptr;
    return !amx_GetAddr(vm, address, &ptr) && *ptr == expected;
}
static cell AMX_NATIVE_CALL mock_format(AMX *vm, cell *p) {
    if (!take("format")) return unexpected(vm, p);
    int which = step - 13;
    const char *formats[] = {"%L: %s\n%d %L\n", "%L: %s\n%d %L / %d %L\n", "%L: %s\n%d %L / %d %L\n"};
    const char *keys[][3] = {{"BEST_SCORE", "POINTS", ""},
                             {"MOST_KILLS", "KILLS", "HEADSHOT"},
                             {"MOST_DAMAGE", "DAMAGE", "HITS"}};
    const cell values[][2] = {{17, 0}, {2, 1}, {42, 3}};
    const char *markers[] = {"A", "BC", "DEF"};
    const int offsets[] = {0, 1, 3};
    if (which == 0) first_output = p[1];
    cell *out = nullptr;
    if (p[0] != (which == 0 ? 9 : 12) * sizeof(cell) ||
        p[1] != first_output + offsets[which] * sizeof(cell) || p[2] != 1023 - offsets[which] ||
        !match(vm, p[3], formats[which]) || !integer(vm, p[4], fake_player) ||
        !match(vm, p[5], keys[which][0]) || !match(vm, p[6], "Tester") ||
        !integer(vm, p[7], values[which][0]) || !integer(vm, p[8], fake_player) ||
        !match(vm, p[9], keys[which][1]) || (which != 0 &&
        (!integer(vm, p[10], values[which][1]) || !integer(vm, p[11], fake_player) ||
        !match(vm, p[12], keys[which][2]))) || amx_GetAddr(vm, p[1], &out))
        return unexpected(vm, p);
    amx_SetString(out, markers[which], 0, 0, 4);
    printf("format %d: offset=%d capacity=%d mock=%s\n", which, offsets[which], p[2], markers[which]);
    return which + 1;
}
static cell AMX_NATIVE_CALL hud_config(AMX *vm, cell *p) {
    if (!take("set_hudmessage") || p[0] != 13 * sizeof(cell) ||
        p[1] != 100 || p[2] != 200 || p[3] != 0 || p[11] != -1) return unexpected(vm, p);
    return 0;
}
static cell AMX_NATIVE_CALL hud(AMX *vm, cell *p) {
    if (!take("show_hudmessage") || p[0] != 3 * sizeof(cell) || p[1] != fake_player ||
        !match(vm, p[2], "%s") || p[3] != first_output || !match(vm, p[3], "ABCDEF"))
        return unexpected(vm, p);
    printf("show_hudmessage: player=%d mock=ABCDEF\n", p[1]);
    return 6;
}
static int run(std::vector<unsigned char> image, int pause, bool stats, int player_count = 0) {
    AMX vm{};
    if (int e = amx_Init(&vm, image.data())) return e;
    const AMX_NATIVE_INFO known[] = {
        {"get_cvar_num", cvar}, {"get_players", players}, {"is_user_connected", connected},
        {"get_user_rstats", rstats}, {"get_user_name", player_name}, {"format", mock_format},
        {"set_hudmessage", hud_config}, {"show_hudmessage", hud}
    };
    amx_Register(&vm, known, int(sizeof(known) / sizeof(*known)));
    int count = 0, name_len = 0;
    if (amx_NumNatives(&vm, &count) || amx_NameLength(&vm, &name_len)) return 101;
    std::vector<char> name(name_len + 1);
    for (int i = 0; i < count; ++i) {
        if (amx_GetNative(&vm, i, name.data())) return 102;
        AMX_NATIVE_INFO fail = {name.data(), unexpected};
        amx_Register(&vm, &fail, 1);
    }
    if (amx_Register(&vm, nullptr, 0)) return 103;
    cell address = 0, *end_stats = nullptr, result = -1;
    int index = 0;
    if (amx_FindPubVar(&vm, "EndRoundStats", &address) ||
        amx_GetAddr(&vm, address, &end_stats) ||
        amx_FindPublic(&vm, "round_end", &index)) return 104;
    *end_stats = stats;
    paused = pause;
    step = 0;
    population = player_count;
    limit = !pause && stats ? (population ? 17 : 6) : 1;
    int err = amx_Exec(&vm, &result, index);
    amx_Cleanup(&vm);
    printf("pause=%d stats=%d players=%d VM=%d result=%d calls=%d/%d\n",
           pause, stats, population, err, result, step, limit);
    return err || result != 0 || step != limit;
}
// Each scenario starts from a copy of the exact compiler image: the original
// interpreter may patch native call sites and execution changes the data.
static int check(const std::vector<unsigned char> &image) {
    for (int scenario = 0; scenario < 4; ++scenario) {
        const int status = run(image, scenario == 0, scenario != 1, scenario == 3);
        if (status != 0) return status;
    }
    return 0;
}

} // namespace stock_dod
