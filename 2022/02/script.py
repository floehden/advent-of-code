class Player:
    rock = ['A','X']
    paper = ['B', 'Y']
    scissor = ['C','Z']
    win = [[3,1],[2,3],[1,2]]

def getScore(list):
    score = 0
    for s in list:
        opponents = [transform(i) for i in s.split()]
        result = opponents[1] + getResult(opponents)
        score+=result
    return score


def getResult(opponents):
    if opponents[0] == opponents[1]:
        return 3
    if opponents in Player.win:
        return 6
    return 0

def transform(object):
    if object in Player.rock:
        return 1
    if object in Player.paper:
        return 2
    if object in Player.scissor:
        return 3
    return 1

if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getScore(lines)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))