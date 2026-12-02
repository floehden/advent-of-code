def gamePossible(input:str) -> int:
    min:dict = {"blue":0,"green":0,"red":0}
    rounds:list = []
    for rs in input.split(";"):
        round = {}
        for color in rs.split(","):
            color = color.strip().replace("\n","")
            round[color.split(" ")[1]] = color.split(" ")[0]
        rounds.append(round)
    
    for round in rounds:
        for key in round.keys():
            if int(round[key]) > int(min[key]):
                min[key] = round[key]
    
    ret = 1
    for key in min.keys():
        if int(min[key]) == 9999:
            continue
        ret = int(min[key]) * ret

    return ret



if __name__ == "__main__":
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    for line in input:
        output.append(gamePossible(line.split(":")[1]))

    print(output)
    ret = 0
    for num in output:
        ret += int(num)
    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
