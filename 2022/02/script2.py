class Player:
    rock = ['A','X']
    paper = ['B', 'Y']
    scissor = ['C','Z']
    classification = {'A':1,'B':2,'C':3} # Rock, Paper Scissors
    loose = {1:3,2:1,3:2}
    win = {1:2,2:3,3:1}

def getScore(list):
    score = 0
    for s in list:
        opponent = Player.classification[s.split()[0]]
        outcome = s.split()[1]        
        score+=getResult(opponent,outcome)
    return score


def getResult(opponent, outcome):
    if outcome == 'Y':
        return 3 + opponent
    if outcome == 'Z':
        return 6 + Player.win[opponent]
    return Player.loose[opponent]

if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getScore(lines)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))