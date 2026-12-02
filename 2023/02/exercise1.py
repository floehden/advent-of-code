
def gamePossible(input:str,max:dict) -> bool:
    rounds:list = []
    for rs in input.split(";"):
        round = {}
        for color in rs.split(","):
            color = color.strip().replace("\n","")
            round[color.split(" ")[1]] = color.split(" ")[0]
        rounds.append(round)
    print(rounds)
    for round in rounds:
        for key in round.keys():
            if int(round[key]) > int(max[key]):
                return False
    return True



if __name__ == "__main__":
    max:dict = {"blue":14,"green":13,"red":12}
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    for line in input:
        gameNumber = line.split(":")[0].split(" ")[1]
        if gamePossible(line.split(":")[1],max):
            output.append(gameNumber)

    print(output)
    ret = 0
    for num in output:
        ret += int(num)
    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
