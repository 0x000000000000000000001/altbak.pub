<?php
// FP-style native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M10FpCmd::class, false)) {
    final class M10FpCmd {
        public function __construct(
            public readonly int $tag,
            public readonly int $arg = 0,
            public readonly mixed $k = null,
            public readonly ?M10FpFree $next = null
        ) {}
    }
    final class M10FpFree {
        public function __construct(
            public readonly int $tag,
            public readonly int $val = 0,
            public readonly ?M10FpCmd $cmd = null,
            public readonly ?self $sub = null,
            public readonly mixed $cont = null
        ) {}
    }
    final class M10FpCont {
        public function __construct(
            public readonly mixed $k,
            public readonly ?self $rest
        ) {}
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        // Free tags: 0=Pure, 1=Impure, 2=Bind
        // Cmd tags: 0=GetState, 1=PutState, 2=EmitVal
        $pure = static function (int $a): M10FpFree {
            return new M10FpFree(0, $a);
        };

        $bindFree = static function (M10FpFree $m, $k): M10FpFree {
            return new M10FpFree(2, 0, null, $m, $k);
        };

        $getState = static function () use ($pure): M10FpFree {
            return new M10FpFree(1, 0, new M10FpCmd(0, 0, $pure));
        };

        $putState = static function (int $s) use ($pure): M10FpFree {
            return new M10FpFree(1, 0, new M10FpCmd(1, $s, null, $pure($s)));
        };

        $emitVal = static function (int $v) use ($pure): M10FpFree {
            return new M10FpFree(1, 0, new M10FpCmd(2, $v, null, $pure($v)));
        };

        $stepProgram = static function (int $x) use ($bindFree, $getState, $putState, $emitVal, $pure): M10FpFree {
            return $bindFree($getState(), static function (int $s) use ($x, $bindFree, $putState, $emitVal, $pure): M10FpFree {
                $sNext = ($s + $x * 3 + 7) % 1000003;
                return $bindFree($putState($sNext), static function (int $_) use ($x, $sNext, $emitVal, $pure): M10FpFree {
                    if ($x % 4 === 0) {
                        return $emitVal($sNext);
                    }
                    return $pure($sNext);
                });
            });
        };

        $buildChain = static function (int $n, M10FpFree $acc) use ($bindFree, $stepProgram): M10FpFree {
            for ($i = 0; $i < $n; $i++) {
                $idx = $i;
                $acc = $bindFree($acc, static function (int $_) use ($idx, $stepProgram): M10FpFree {
                    return $stepProgram($idx);
                });
            }
            return $acc;
        };

        $runFree = static function (int $st0, int $em0, M10FpFree $prog0): int {
            $st = $st0;
            $em = $em0;
            $prog = $prog0;
            $stk = null;
            while (true) {
                if ($prog->tag === 0) {
                    if ($stk === null) {
                        return ($st * 7 + $em) % 1000003;
                    }
                    $k = $stk->k;
                    $stk = $stk->rest;
                    $prog = $k($prog->val);
                } elseif ($prog->tag === 2) {
                    $stk = new M10FpCont($prog->cont, $stk);
                    $prog = $prog->sub;
                } else {
                    $cmd = $prog->cmd;
                    if ($cmd->tag === 0) {
                        $prog = ($cmd->k)($st);
                    } elseif ($cmd->tag === 1) {
                        $st = $cmd->arg;
                        $prog = $cmd->next;
                    } else {
                        $em = ($em * 31 + $cmd->arg) % 1000003;
                        $prog = $cmd->next;
                    }
                }
            }
        };

        return function ($count) use ($buildChain, $pure, $runFree) {
            $prog = $buildChain($count, $pure(0));
            return $runFree(17, 0, $prog);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
