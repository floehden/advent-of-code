

if __name__ == "__main__":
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
