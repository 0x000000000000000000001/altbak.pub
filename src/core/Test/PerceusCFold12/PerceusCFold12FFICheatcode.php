<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M03ImpArena::class, false)) {
    final class M03ImpArena {
        public array $tag = [];
        public array $val = [];
        public array $l = [];
        public array $r = [];
        public int $len = 0;

        private function mk(int $t, int $v, int $l, int $r): int {
            $id = $this->len++;
            $this->tag[$id] = $t;
            $this->val[$id] = $v;
            $this->l[$id] = $l;
            $this->r[$id] = $r;
            return $id;
        }

        private function build(int $n, int $v): int {
            if ($n === 0) {
                return $v === 0 ? $this->mk(0, 1, 0, 0) : $this->mk(1, $v, 0, 0);
            }
            $l = $this->build($n - 1, $v + 1);
            $r = $this->build($n - 1, $v > 1 ? $v - 1 : 0);
            return $this->mk(2, 0, $l, $r);
        }

        private function appendOp(int $op, int $e1, int $e2): int {
            $chain = [];
            $cur = $e1;
            while ($this->tag[$cur] === $op) {
                $chain[] = $this->l[$cur];
                $cur = $this->r[$cur];
            }
            $res = $this->mk($op, 0, $cur, $e2);
            for ($i = \count($chain) - 1; $i >= 0; $i--) {
                $res = $this->mk($op, 0, $chain[$i], $res);
            }
            return $res;
        }

        private function reassoc(int $id): int {
            $t = $this->tag[$id];
            if ($t === 2 || $t === 3) {
                $l = $this->reassoc($this->l[$id]);
                $r = $this->reassoc($this->r[$id]);
                return $this->appendOp($t, $l, $r);
            }
            return $id;
        }

        private function fold(int $id): int {
            $t = $this->tag[$id];
            if ($t === 2) {
                $a = $this->fold($this->l[$id]);
                $b = $this->fold($this->r[$id]);
                $ta = $this->tag[$a];
                $tb = $this->tag[$b];
                if ($ta === 1 && $tb === 1) {
                    return $this->mk(1, ($this->val[$a] + $this->val[$b]) % 1000003, 0, 0);
                }
                if ($ta === 1 && $tb === 2) {
                    $br = $this->r[$b];
                    if ($this->tag[$br] === 1) {
                        $c = $this->mk(1, ($this->val[$a] + $this->val[$br]) % 1000003, 0, 0);
                        return $this->mk(2, 0, $c, $this->l[$b]);
                    }
                    $bl = $this->l[$b];
                    if ($this->tag[$bl] === 1) {
                        $c = $this->mk(1, ($this->val[$a] + $this->val[$bl]) % 1000003, 0, 0);
                        return $this->mk(2, 0, $c, $br);
                    }
                }
                return $this->mk(2, 0, $a, $b);
            }
            if ($t === 3) {
                $a = $this->fold($this->l[$id]);
                $b = $this->fold($this->r[$id]);
                $ta = $this->tag[$a];
                $tb = $this->tag[$b];
                if ($ta === 1 && $tb === 1) {
                    return $this->mk(1, ($this->val[$a] * $this->val[$b]) % 1000003, 0, 0);
                }
                if ($ta === 1 && $tb === 3) {
                    $br = $this->r[$b];
                    if ($this->tag[$br] === 1) {
                        $c = $this->mk(1, ($this->val[$a] * $this->val[$br]) % 1000003, 0, 0);
                        return $this->mk(3, 0, $c, $this->l[$b]);
                    }
                    $bl = $this->l[$b];
                    if ($this->tag[$bl] === 1) {
                        $c = $this->mk(1, ($this->val[$a] * $this->val[$bl]) % 1000003, 0, 0);
                        return $this->mk(3, 0, $c, $br);
                    }
                }
                return $this->mk(3, 0, $a, $b);
            }
            return $id;
        }

        private function evalExpr(int $id): int {
            $t = $this->tag[$id];
            if ($t === 0) {
                return 0;
            }
            if ($t === 1) {
                return $this->val[$id];
            }
            if ($t === 2) {
                return ($this->evalExpr($this->l[$id]) + $this->evalExpr($this->r[$id])) % 1000003;
            }
            return ($this->evalExpr($this->l[$id]) * $this->evalExpr($this->r[$id])) % 1000003;
        }

        public function run(int $n): int {
            $this->len = 0;
            $e = $this->build($n, 1);
            $v1 = $this->evalExpr($e);
            $v2 = $this->evalExpr($this->fold($this->reassoc($e)));
            return ($v1 * 3 + $v2) % 1000003;
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $arena = new M03ImpArena();
        return function ($count) use ($arena) {
            return $arena->run($count);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
