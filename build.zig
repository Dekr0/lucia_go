const GOOSE_DBSTRING = "database";
const GOOSE_MIGRATION_DIR = "sql/schema";
const GOOSE_DRIVER = "sqlite3";

const BuildError = error
{
    AvailableExitNonZeroError,
    AvailableStderrError,
    InstallError,
    NotAvailableError,
    MissMigrationDirectionError,
    MissHOMEError
};

pub fn build(b: *std.Build) !void
{
    const check_go_step = b.step("check-go", "Check status of Go");
    check_go_step.makeFn = checkGo;

    const check_goose_step = b.step("check-goose", "Check status of goose");
    check_goose_step.makeFn = checkGoose;
    check_goose_step.dependOn(check_go_step);

    const check_sqlc_step = b.step("check-sqlc", "Check status of sqlc");
    check_sqlc_step.makeFn = checkSqlc;
    check_sqlc_step.dependOn(check_go_step);

    const install_goose_step = b.step("install-goose", "install goose");
    install_goose_step.makeFn = installGoose;
    install_goose_step.dependOn(check_go_step);

    const install_sqlc_step = b.step("install-sqlc", "install sqlc");
    install_sqlc_step.makeFn = installSqlc;
    install_sqlc_step.dependOn(check_go_step);

    const setup_step = b.step("setup", "setup development environment");
    setup_step.dependOn(install_goose_step);
    setup_step.dependOn(install_sqlc_step);

    const check_step = b.step("check", "check development environment");
    check_step.dependOn(check_goose_step);
    check_step.dependOn(check_sqlc_step);

    const sql_binding_step = b.step("sql-binding", "generate sql binding using sqlc");
    sql_binding_step.makeFn = sqlBinding;
    sql_binding_step.dependOn(check_sqlc_step);

    const migrate_up_step = b.step("migration-up", "database migration up");
    migrate_up_step.makeFn = migrationUp;
    migrate_up_step.dependOn(check_goose_step);

    const migrate_down_step = b.step("migration-down", "database migration down");
    migrate_down_step.makeFn = migrationDown;
    migrate_down_step.dependOn(check_goose_step);

    // maybe more test step
    const go_test_step = b.step("go-test", "go test");
    go_test_step.makeFn = goTest;
    go_test_step.dependOn(check_go_step);
}

pub fn check(check_cmd: []const []const u8, exec_name: []const u8) anyerror!bool
{
    var arena = std.heap.ArenaAllocator.init(std.heap.page_allocator);
    const allocator = arena.allocator();
    defer arena.deinit();
    const res = std.process.Child.run(.{
        .allocator = allocator,
        .argv = check_cmd,
    }) catch |err| switch (err)
    {
        error.FileNotFound => 
        {
            std.log.info("{s} is not found", .{ exec_name });
            return false;
        },
        else => return err
    };

    std.log.info("{s} is found: {s}", .{ exec_name, res.stdout });

    if (res.term.Exited != 0)
    {
        const argvs = try std.mem.concat(allocator, u8, check_cmd);
        std.log.err("{s} exited with non-zero.", .{ argvs });
        return BuildError.AvailableExitNonZeroError; 
    }

    if (res.stderr.len > 0)
    {
        const argvs = try std.mem.concat(allocator, u8, check_cmd);
        std.log.err("{s} error: {s}", .{ argvs, res.stderr });
        return BuildError.AvailableStderrError;
    }

    return true;
}

// maybe too DRY because some install are multi-steps.
pub fn install(
    install_cmd: []const []const u8,
    check_cmd:   []const []const u8,
    exec_name:   []const u8,
) anyerror!void
{
    var arena = std.heap.ArenaAllocator.init(std.heap.page_allocator);
    const allocator = arena.allocator();
    defer arena.deinit();

    const argvs = try std.mem.concat(allocator, u8, install_cmd);
    std.log.info("{s}", .{ argvs });

    const res = std.process.Child.run(.{
        .allocator = allocator,
        .argv = install_cmd,
    }) catch |install_err|
    {
        std.log.err("Failed to install goose as a dependency: {any}", .{ install_err });
        return install_err;
    };

    if (res.term.Exited != 0)
    {
        std.log.err("{s} exited with non-zero.", .{ argvs });
        return BuildError.InstallError; 
    }

    if (res.stderr.len > 0)
    {
        std.log.err("{s} error: {s}", .{ argvs, res.stderr });
        return BuildError.InstallError;
    }

    std.log.info("{s}", .{ res.stdout });
    const found = try check(check_cmd, "goose");
    if (found)
    {
        return;
    }

    std.log.warn("Installed {s} but PATH environmental vairable might require refresh", .{ exec_name });
}

pub fn checkGo(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    _ = try check(&.{ "go", "version" }, "golang");
}

pub fn checkGoose(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    const dependency = "goose";
    const available_argv: []const []const u8 = &.{ "goose", "-version" };

    const found = try check(available_argv, dependency);
    if (found)
    {
        return;
    }

    return BuildError.NotAvailableError;
}

pub fn installGoose(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    const dependency = "goose";
    const install_argv: []const []const u8 = &.{
        "go", "install", "github.com/pressly/goose/v3/cmd/goose@latest",
    };
    const available_argv: []const []const u8 = &.{ "goose", "-version" };

    const found = try check(available_argv, dependency);
    if (found)
    {
        return;
    }

    try install(install_argv, available_argv, dependency);
}

pub fn checkSqlc(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    const dependency = "sqlc";
    const available_argv: []const []const u8 = &.{ "sqlc", "version" };

    const found = try check(available_argv, dependency);
    if (found)
    {
        return;
    }

    return BuildError.NotAvailableError;
}

pub fn installSqlc(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    const dependency = "sqlc";
    const install_argv: []const []const u8 = &.{
        "go", "install", "github.com/sqlc-dev/sqlc/cmd/sqlc@latest",
    };
    const available_argv: []const []const u8 = &.{ "sqlc", "version" };

    const found = try check(available_argv, dependency);
    if (found)
    {
        return;
    }

    try install(install_argv, available_argv, dependency);
}

pub fn sqlBinding(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    var arena = std.heap.ArenaAllocator.init(std.heap.page_allocator);
    const allocator = arena.allocator();
    defer arena.deinit();

    const res = try std.process.Child.run(.{
        .allocator = allocator,
        .argv = &.{ "sqlc", "generate", },
    });

    if (res.term.Exited != 0)
    {
        std.log.err("sqlc generate exited with non-zero: {s}", .{ res.stderr });
        return BuildError.AvailableExitNonZeroError;
    }
    
    if (res.stderr.len > 0)
    {
        std.log.err("sqlc generate: {s}", .{ res.stderr });
        return BuildError.AvailableStderrError;
    }
}

pub fn migrationUp(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    var arena = std.heap.ArenaAllocator.init(
        std.heap.page_allocator
    );
    const allocator = arena.allocator();
    defer arena.deinit();

    var env_map = std.process.EnvMap.init(allocator);
    try env_map.put("GOOSE_DBSTRING", GOOSE_DBSTRING);
    try env_map.put("GOOSE_MIGRATION_DIR", GOOSE_MIGRATION_DIR);
    try env_map.put("GOOSE_DRIVER", GOOSE_DRIVER);

    const argv: []const []const u8 = &.{ "goose", "up" };
    const argvs: []u8 = try std.mem.concat(allocator, u8, argv);

    const res = try std.process.Child.run(.{
        .allocator = allocator,
        .argv = argv,
        .env_map = &env_map,
    });

    if (res.term.Exited != 0)
    {
        std.log.err("{s} exited with non-zero: {s}", .{ argvs, res.stderr });
        return BuildError.AvailableExitNonZeroError;
    }

    std.log.info("{s}: {s}", .{ argvs, res.stderr });
}

// export records before down migration
pub fn migrationDown(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    var arena = std.heap.ArenaAllocator.init(
        std.heap.page_allocator
    );
    const allocator = arena.allocator();
    defer arena.deinit();

    var env_map = std.process.EnvMap.init(allocator);
    try env_map.put("GOOSE_DBSTRING", GOOSE_DBSTRING);
    try env_map.put("GOOSE_MIGRATION_DIR", GOOSE_MIGRATION_DIR);
    try env_map.put("GOOSE_DRIVER", GOOSE_DRIVER);

    const argv: []const []const u8 = &.{ "goose", "down" };
    const argvs: []u8 = try std.mem.concat(allocator, u8, argv);

    const res = try std.process.Child.run(.{
        .allocator = allocator,
        .argv = argv,
        .env_map = &env_map,
    });

    if (res.term.Exited != 0)
    {
        std.log.err("{s} exited with non-zero: {s}", .{ argvs, res.stderr });
        return BuildError.AvailableExitNonZeroError;
    }

    std.log.info("{s}: {s}", .{ argvs, res.stderr });
}

pub fn goTest(_: *std.Build.Step, _: std.Build.Step.MakeOptions) anyerror!void
{
    var arena = std.heap.ArenaAllocator.init(
        std.heap.page_allocator,
    );
    const allocator = arena.allocator();
    defer arena.deinit();

    const cwd = try std.process.getCwdAlloc(allocator);
    const abs_goose_dbstring = try std.fs.path.join(
        allocator,
        &.{
            cwd, GOOSE_DBSTRING
        }
    );

    var env_map = try std.process.getEnvMap(allocator);
    try env_map.put("GOOSE_DBSTRING", abs_goose_dbstring);

    const argv: []const []const u8 = &.{
        "go",
        "test",
        "-v",
        "./tests/authen",
    };
    const argvs: []u8 = try std.mem.concat(allocator, u8, argv);

    _ = try std.process.Child.run(.{
        .allocator = allocator,
        .argv = &.{ "go", "clean", "-testcache" },
    });

    const res = try std.process.Child.run(.{
        .allocator = allocator,
        .argv = argv,
        .env_map = &env_map,
    });

    if (res.term.Exited != 0)
    {
        std.log.err("{s} exited with non-zero: {s}", .{ argvs, res.stdout });
        return BuildError.AvailableExitNonZeroError;
    }

    std.log.info("{s}: {s}", .{ argvs, res.stdout });
}

const std = @import("std");
