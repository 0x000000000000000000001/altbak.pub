<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M08ImpParser::class, false)) {
    final class M08ImpParser {
        public string $s = '';
        public int $len = 0;
        public int $pos = 0;
        public array $envNames = [];
        public array $envVals = [];
        public int $nenv = 0;

        private function skipWs(): void {
            $s = $this->s;
            $len = $this->len;
            $p = $this->pos;
            while ($p < $len && $s[$p] === ' ') {
                $p++;
            }
            $this->pos = $p;
        }

        private function atom(): int {
            $this->skipWs();
            $p = $this->pos;
            $len = $this->len;
            if ($p >= $len) {
                return 0;
            }
            $s = $this->s;
            $c = $s[$p];
            if ($c === '(') {
                $this->pos = $p + 1;
                $v = $this->expr();
                $this->skipWs();
                $this->pos++;
                return $v;
            }
            if ($c >= '0' && $c <= '9') {
                $v = 0;
                while ($p < $len) {
                    $d = \ord($s[$p]) - 48;
                    if ($d < 0 || $d > 9) {
                        break;
                    }
                    $v = $v * 10 + $d;
                    $p++;
                }
                $this->pos = $p;
                return $v;
            }
            $start = $p;
            while ($p < $len) {
                $ch = $s[$p];
                if (($ch >= 'a' && $ch <= 'z') || ($ch >= '0' && $ch <= '9')) {
                    $p++;
                } else {
                    break;
                }
            }
            $this->pos = $p;
            $nm = \substr($s, $start, $p - $start);
            for ($i = $this->nenv - 1; $i >= 0; $i--) {
                if ($this->envNames[$i] === $nm) {
                    return $this->envVals[$i];
                }
            }
            return 0;
        }

        private function mul(): int {
            $lhs = $this->atom();
            while (true) {
                $this->skipWs();
                if ($this->pos < $this->len && $this->s[$this->pos] === '*') {
                    $this->pos++;
                    $lhs = ($lhs * $this->atom()) % 1000003;
                } else {
                    break;
                }
            }
            return $lhs;
        }

        private function add(): int {
            $lhs = $this->mul();
            while (true) {
                $this->skipWs();
                if ($this->pos < $this->len) {
                    $ch = $this->s[$this->pos];
                    if ($ch === '+') {
                        $this->pos++;
                        $lhs = ($lhs + $this->mul()) % 1000003;
                        continue;
                    }
                    if ($ch === '-') {
                        $this->pos++;
                        $r = ($lhs - $this->mul() + 1000003) % 1000003;
                        $lhs = $r < 0 ? $r + 1000003 : $r;
                        continue;
                    }
                }
                break;
            }
            return $lhs;
        }

        public function expr(): int {
            $this->skipWs();
            $p = $this->pos;
            $s = $this->s;
            $len = $this->len;
            if ($p + 4 <= $len && $s[$p] === 'l' && $s[$p + 1] === 'e' && $s[$p + 2] === 't' && $s[$p + 3] === ' ') {
                $p += 4;
                while ($p < $len && $s[$p] === ' ') {
                    $p++;
                }
                $start = $p;
                while ($p < $len) {
                    $ch = $s[$p];
                    if (($ch >= 'a' && $ch <= 'z') || ($ch >= '0' && $ch <= '9')) {
                        $p++;
                    } else {
                        break;
                    }
                }
                $nm = \substr($s, $start, $p - $start);
                while ($p < $len && $s[$p] === ' ') {
                    $p++;
                }
                $this->pos = $p + 1; // '='
                $rhs = $this->expr();
                $this->skipWs();
                $this->pos += 3; // "in "
                $saved = $this->nenv;
                $this->envNames[$saved] = $nm;
                $this->envVals[$saved] = $rhs;
                $this->nenv = $saved + 1;
                $body = $this->expr();
                $this->nenv = $saved;
                return $body;
            }
            if ($p + 3 <= $len && $s[$p] === 'i' && $s[$p + 1] === 'f' && $s[$p + 2] === ' ') {
                $this->pos = $p + 3;
                $cond = $this->expr();
                $this->skipWs();
                $this->pos++; // '?'
                $tbr = $this->expr();
                $this->skipWs();
                $this->pos++; // ':'
                $fbr = $this->expr();
                return $cond > 0 ? $tbr : $fbr;
            }
            return $this->add();
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $progs = [];
        for ($i = 0; $i < $size; $i++) {
            $a = (($i * 7 + 3) % 41) + 1;
            $b = (($i * 11 + 5) % 29) + 1;
            $c = (($i * 13 + 2) % 19) + 1;
            $progs[$i] = 'let x = ' . $a . ' * ' . $b . ' + ' . $c
                . ' in let y = x - ' . $b . ' * 3 in if y ? (x + y) * ' . $c . ' : x * 2 + ' . $a;
        }
        $parser = new M08ImpParser();
        return function ($count) use ($progs, $parser) {
            $total = 0;
            for ($i = 0; $i < $count; $i++) {
                $src = $progs[$i];
                $parser->s = $src;
                $parser->len = \strlen($src);
                $parser->pos = 0;
                $parser->nenv = 0;
                $total = ($total * 31 + $parser->expr()) % 1000003;
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
