// main: Pipeline driver for all 7 labs.
// Usage: go run ./main/main.go [--dump-tokens] [--dump-ast] [--no-optimize] [--no-semantic] <file.lang>
// Or pipe source via stdin.
package main

import (
	"compilers/interpreter"
	"compilers/lexer"
	"compilers/optimizer"
	"compilers/parser"
	"compilers/semantic"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	dumpTokens  := flag.Bool("dump-tokens", false, "print token stream (Lab 1)")
	dumpAST     := flag.Bool("dump-ast", false, "print AST after optimization (Lab 2+6)")
	noOptimize  := flag.Bool("no-optimize", false, "skip AST optimizer (Lab 6)")
	noSemantic  := flag.Bool("no-semantic", false, "skip semantic analysis (Lab 3)")
	flag.Parse()

	var source string
	if flag.NArg() > 0 {
		data, err := os.ReadFile(flag.Arg(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		source = string(data)
	} else {
		// Read from stdin for quick experiments
		buf := new(strings.Builder)
		tmp := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(tmp)
			if n > 0 {
				buf.Write(tmp[:n])
			}
			if err != nil {
				break
			}
		}
		source = buf.String()
	}

	// ── Lab 1: Lexer ─────────────────────────────────────────────
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lexer error: %v\n", err)
		os.Exit(1)
	}
	if *dumpTokens {
		fmt.Println("=== TOKENS ===")
		for _, t := range tokens {
			fmt.Println(" ", t)
		}
		fmt.Println()
	}

	// ── Lab 2: Parser ─────────────────────────────────────────────
	prog, parseErrs := parser.Parse(tokens)
	if len(parseErrs) > 0 {
		fmt.Fprintln(os.Stderr, "parse errors:")
		for _, e := range parseErrs {
			fmt.Fprintln(os.Stderr, " ", e)
		}
		os.Exit(1)
	}

	// ── Lab 3: Semantic Analysis ───────────────────────────────────
	if !*noSemantic {
		semErrs, semWarns := semantic.Analyze(prog)
		for _, w := range semWarns {
			fmt.Fprintf(os.Stderr, "warning: %s\n", w)
		}
		if len(semErrs) > 0 {
			fmt.Fprintln(os.Stderr, "semantic errors:")
			for _, e := range semErrs {
				fmt.Fprintln(os.Stderr, " ", e)
			}
			os.Exit(1)
		}
	}

	// ── Lab 6: Optimizer ──────────────────────────────────────────
	if !*noOptimize {
		prog = optimizer.Optimize(prog)
	}
	if *dumpAST {
		fmt.Println("=== AST (post-optimize) ===")
		optimizer.PrintAST(prog, 1)
		fmt.Println()
	}

	// ── Lab 4+5+7: Interpreter ────────────────────────────────────
	interp := interpreter.New()
	if err := interp.Run(prog); err != nil {
		fmt.Fprintf(os.Stderr, "runtime error: %v\n", err)
		os.Exit(1)
	}
}
