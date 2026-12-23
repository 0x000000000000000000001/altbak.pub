-- | Unified 16/16 official Bend 2 runtime suite (`big` scale).
-- | 100% standard PureScript (zero FFI, zero GPU APIs, zero pragmas).
module Scaling.Bend2.All (main) where

import Prelude

import Effect (Effect)
import Scaling.Bend2.Bfs (runBfs)
import Scaling.Bend2.Common (benchCase)
import Scaling.Bend2.EditDist (runEditDist)
import Scaling.Bend2.GameOfLife (runGameOfLife)
import Scaling.Bend2.HashMap (runHashMap)
import Scaling.Bend2.KMeans (runKMeans)
import Scaling.Bend2.Lexer (runLexer)
import Scaling.Bend2.Mandelbrot (runMandelbrot)
import Scaling.Bend2.Merkle (runMerkle)
import Scaling.Bend2.NBody (runNBody)
import Scaling.Bend2.Queens (runQueens)
import Scaling.Bend2.Raytrace (runRaytrace)
import Scaling.Bend2.SymReg (runSymReg)
import Scaling.Bend2.Terrain (runTerrain)
import Scaling.Bend2.TreeBitonic (runTreeBitonic)
import Scaling.Bend2.TreeMatMul (runTreeMatMul)
import Scaling.Bend2.TreeRadix (runTreeRadix)

main :: Effect Unit
main = do
  benchCase "bfs/big" 1 (\_ -> runBfs 19)
  benchCase "editdist/big" 1 (\_ -> runEditDist 15)
  benchCase "gameoflife/big" 1 (\_ -> runGameOfLife 18 32)
  benchCase "hashmap/big" 1 (\_ -> runHashMap 11 16384)
  benchCase "kmeans/big" 1 (\_ -> runKMeans 6 20 19)
  benchCase "lexer/big" 1 (\_ -> runLexer 23)
  benchCase "mandelbrot/big" 1 (\_ -> runMandelbrot 18 51)
  benchCase "merkle/big" 1 (\_ -> runMerkle 22 1337)
  benchCase "nbody/big" 1 (\_ -> runNBody 17 300)
  benchCase "queens/big" 1 (\_ -> runQueens 17 17 11730)
  benchCase "raytrace/big" 1 (\_ -> runRaytrace 12 6000)
  benchCase "symreg/big" 1 (\_ -> runSymReg 18 110 32)
  benchCase "terrain/big" 1 (\_ -> runTerrain 16 5)
  benchCase "tree-bitonic/big" 1 (\_ -> runTreeBitonic 23)
  benchCase "tree-matmul/big" 1 (\_ -> runTreeMatMul 7 9 384)
  benchCase "tree-radix/big" 1 (\_ -> runTreeRadix 22)
