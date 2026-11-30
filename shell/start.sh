#!/bin/bash

SESSION="dev"

# Don't create the session if it already exists
tmux has-session -t "$SESSION" 2>/dev/null
if [ $? -eq 0 ]; then
    tmux attach -t "$SESSION"
    exit 0
fi

# Create session
tmux new-session -d -s "$SESSION"

# Initial layout:
#
# +-----------+-----------+
# |     A     |     B     |
# +-----------+-----------+
# |     E     |     F     |
# +-----------+-----------+

tmux split-window -h          # Pane 1 (B)
tmux split-window -v          # Pane 2 (F)
tmux select-pane -t 0
tmux split-window -v          # Pane 3 (E)

# Split B into B/C
#
# +----------------------+-------------+
# |          A           |      B      |
# |                      +-------------+
# |                      |      C      |
# +----------------------+-------------+
# |          E           |      F      |
# +----------------------+-------------+

tmux select-pane -t 1
tmux split-window -v          # Pane 4 (C)

# Make B a little shorter (optional)
tmux resize-pane -t 1 -D 5

# A
tmux send-keys -t 0 "nvim ~/.steward" C-m

# B
tmux send-keys -t 1 'stopwatch -c --label "self"' C-m

# C
tmux send-keys -t 4 "top" C-m

# E
tmux send-keys -t 3 "cd ~/Code" C-m

# F
tmux send-keys -t 2 "cd ~/Code" C-m

# Focus on the editor
tmux select-pane -t 0

tmux attach -t "$SESSION"
