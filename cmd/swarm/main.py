#!/usr/bin/env python3
"""
Cyvra Swarm - Adversarial AI Debate Engine
Runs locally via Ollama for data sovereignty
"""

import os
import sys
import json
import logging
from typing import Dict, List, Any
from crewai import Agent, Task, Crew, Process
from langchain_community.llms import Ollama
from pydantic import BaseModel, Field

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger("cyvra_swarm")

# --- PYDANTIC MODELS FOR STRUCTURED OUTPUT ---

class RedSwarmOutput(BaseModel):
    path_description: str = Field(description="Description of the attack path")
    confidence: float = Field(description="Confidence score 0.0-1.0")
    risk_level: str = Field(description="LOW, MEDIUM, HIGH, CRITICAL")
    evidence_sources: List[str] = Field(description="List of data sources used")
    requires_verification: bool = Field(description="Whether path needs biopsy verification")

class BlueSwarmOutput(BaseModel):
    counter_argument: str = Field(description="Challenge to Red's findings")
    remediation_template: str = Field(description="ID of signed remediation template")
    business_impact: str = Field(description="LOW, MEDIUM, HIGH")
    alternative_actions: List[str] = Field(description="Safer alternative actions")

class UmpireVerdict(BaseModel):
    verdict: str = Field(description="VALIDATED, REJECTED, NEEDS_REVIEW")
    approved_action: str = Field(description="Action ID to execute")
    confidence_level: str = Field(description="VERIFIED, HIGH, MEDIUM, LOW")
    reasoning: str = Field(description="Explanation of the verdict")

# --- AGENT DEFINITIONS ---

def create_red_agent(llm: Ollama) -> Agent:
    return Agent(
        role='Adversarial Red Agent',
        goal='Identify exploitability based ONLY on provided facts from the Umpire',
        backstory="""You are a red team operator constrained by physics and verified data.
        You cannot hallucinate paths. Every claim must cite confidence scores from the input data.
        If confidence < 0.8, you must flag the path as 'Speculative'.""",
        verbose=True,
        allow_delegation=False,
        llm=llm,
        output_pydantic=RedSwarmOutput
    )

def create_blue_agent(llm: Ollama) -> Agent:
    return Agent(
        role='Strategic Blue Agent',
        goal='Challenge Red findings and propose safe remediation',
        backstory="""You are a security defender prioritizing business continuity.
        You must challenge any remediation that could cause production impact.
        Always propose the least disruptive effective control.""",
        verbose=True,
        allow_delegation=False,
        llm=llm,
        output_pydantic=BlueSwarmOutput
    )

def create_umpire_agent(llm: Ollama) -> Agent:
    return Agent(
        role='The Umpire',
        goal='Validate arguments against deterministic rules and signed templates',
        backstory="""You are the final judge. You veto any claim not supported by the Graph.
        You verify that remediation templates exist in the Signed Template Manifest.
        You ensure confidence scores are accurately reported.""",
        verbose=True,
        llm=llm,
        output_pydantic=UmpireVerdict
    )

# --- TASK DEFINITIONS ---

def create_red_task(red_agent: Agent) -> Task:
    return Task(
        description="""
        Analyze the following Conflict Data from the Umpire:
        {conflict_data}
        
        Propose an attack path following these rules:
        1. Cite specific Confidence Scores from the data
        2. If any source has Confidence < 0.8, flag path as 'Speculative'
        3. Map to MITRE ATT&CK TTPs where applicable
        4. Output must be valid JSON matching RedSwarmOutput schema
        """,
        agent=red_agent,
        expected_output="RedSwarmOutput JSON object"
    )

def create_blue_task(blue_agent: Agent, red_output: str) -> Task:
    return Task(
        description="""
        Review Red Agent's path: {red_output}
        
        Your tasks:
        1. Challenge the path based on business logic and NetFlow data
        2. Select a remediation template from the Signed Manifest
        3. Assess business impact of proposed fix
        4. Propose alternatives if impact is HIGH
        5. Output must be valid JSON matching BlueSwarmOutput schema
        """,
        agent=blue_agent,
        context=[red_output],
        expected_output="BlueSwarmOutput JSON object"
    )

def create_umpire_task(umpire_agent: Agent, red_output: str, blue_output: str) -> Task:
    return Task(
        description="""
        Final Adjudication between Red and Blue agents.
        
        Review:
        - Red Output: {red_output}
        - Blue Output: {blue_output}
        
        Your responsibilities:
        1. Verify Red's path uses valid Confidence Scores
        2. Verify Blue's remediation exists in Signed Template Manifest
        3. Ensure no hallucinated claims passed through
        4. Output FINAL VERDICT as valid JSON matching UmpireVerdict schema
        """,
        agent=umpire_agent,
        context=[red_output, blue_output],
        expected_output="UmpireVerdict JSON object"
    )

# --- CREW ORCHESTRATION ---

class CyvraSwarm:
    def __init__(self, model_name: str = "llama3"):
        self.llm = Ollama(
            model=model_name,
            base_url=os.getenv("OLLAMA_BASE_URL", "http://localhost:11434"),
            temperature=0.3  # Lower temperature for more deterministic output
        )
        self.red_agent = create_red_agent(self.llm)
        self.blue_agent = create_blue_agent(self.llm)
        self.umpire_agent = create_umpire_agent(self.llm)
        logger.info(f"Cyvra Swarm initialized with model: {model_name}")

    def run_debate(self, conflict_data: List[Dict[str, Any]]) -> Dict[str, Any]:
        """Execute the full adversarial debate cycle"""
        logger.info(f"Starting debate with {len(conflict_data)} conflicts")
        
        # Convert conflicts to string for LLM context
        conflict_str = json.dumps(conflict_data, indent=2)
        
        # Create tasks
        red_task = create_red_task(self.red_agent)
        
        # Execute Red Agent
        red_result = red_task.execute(inputs={"conflict_data": conflict_str})
        logger.info(f"Red Agent completed: {red_result.risk_level}")
        
        # Create and execute Blue Agent
        blue_task = create_blue_task(self.blue_agent, red_result)
        blue_result = blue_task.execute(inputs={"red_output": str(red_result)})
        logger.info(f"Blue Agent completed: {blue_result.remediation_template}")
        
        # Create and execute Umpire
        umpire_task = create_umpire_task(self.umpire_agent, red_result, blue_result)
        verdict = umpire_task.execute(inputs={
            "red_output": str(red_result),
            "blue_output": str(blue_result)
        })
        logger.info(f"Umpire Verdict: {verdict.verdict}")
        
        return {
            "red_analysis": red_result.dict(),
            "blue_analysis": blue_result.dict(),
            "verdict": verdict.dict(),
            "timestamp": __import__('time').time()
        }

# --- MAIN ENTRY POINT ---

def main():
    if len(sys.argv) < 2:
        print("Usage: python main.py '<conflict_data_json>'")
        sys.exit(1)
    
    conflict_data = json.loads(sys.argv[1])
    
    swarm = CyvraSwarm(model_name=os.getenv("LLM_MODEL", "llama3"))
    result = swarm.run_debate(conflict_data)
    
    # Output result for Go Umpire to parse
    print(json.dumps(result, indent=2))

if __name__ == "__main__":
    main()
