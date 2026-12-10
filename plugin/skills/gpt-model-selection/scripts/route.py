"""Suggest a GPT model for a classified task and optionally launch Codex."""

import argparse
import os
import shlex
import sys


SOL = "gpt-6.2-sol"
LUNA = "gpt-6-luna"
ROUTES = {
    "design": ("gpt-6.2-astra", "high"),
    "implementation": (SOL, "medium"),
    "review": (SOL, "medium"),
    "skill-authoring": (SOL, "high"),
    "editorial": ("gpt-6.1-terra", "medium"),
    "visual": ("gpt-6.1-terra", "medium"),
    "extraction": (LUNA, "low"),
    "mechanical": (LUNA, "medium"),
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("task", choices=ROUTES)
    parser.add_argument(
        "--checkable", action="store_true",
        help="the acceptance criteria and a way to independently check them are known",
    )
    parser.add_argument("--run", action="store_true", help="open an interactive Codex session")
    args = parser.parse_args()

    model, effort = ROUTES[args.task]
    if model == LUNA and not args.checkable:
        model, effort = ROUTES["implementation"]
        print("Using Sol because independent acceptance checks were not specified.", file=sys.stderr)

    command = ["codex", "--model", model, "--config", f'model_reasoning_effort="{effort}"']
    print(shlex.join(command), flush=True)
    if args.run:
        try:
            os.execvp(command[0], command)
        except OSError as error:
            parser.exit(1, f"Could not launch Codex: {error}\n")


if __name__ == "__main__":
    main()
